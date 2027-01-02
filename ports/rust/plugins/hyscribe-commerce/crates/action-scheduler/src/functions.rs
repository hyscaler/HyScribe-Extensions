// SPDX-License-Identifier: AGPL-3.0-or-later

//! Action Scheduler's API, `functions.php`: the `as_*()` functions.

use alloc::string::{String, ToString};
use alloc::vec;
use alloc::vec::Vec;

use hyscribe_sdk::{Plugin, Value, hooks};

use crate::expression::Cron;
use crate::json::Json;
use crate::schedule::{Recurrence, Schedule};
use crate::store::{
    Action, Kind, PENDING, Query, RUNNING, Scheduler, Thrown, clamp, empty, now, translated,
};

/// When `as_next_scheduled_action()` says an action runs next.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Next {
    /// None is pending or running (PHP's `false`).
    None,
    /// One is running, or an async action is pending (`true`).
    Undated,
    /// The Unix time a pending one runs at.
    At(i64),
}

/// PHP's `empty()` of the arguments.
fn no_args(args: &Json) -> bool {
    match args {
        Json::Null => true,
        Json::Bool(b) => !b,
        Json::Int(n) => *n == 0,
        Json::Float(f) => *f == 0.0,
        Json::Str(text) => empty(text),
        Json::Array(items) => items.is_empty(),
    }
}

impl<P: Plugin> Scheduler<P> {
    /// The `pre_as_*` filter: none to go on, else the id to answer.
    fn pre(&self, hook: &str, args: &[Value]) -> Option<i64> {
        match hooks::filter::<P>(hook, Value::Null, args) {
            Value::Null => None,
            Value::Int(id) => Some(id),
            _ => Some(0),
        }
    }

    /// `ActionScheduler_ActionFactory::create()`: the action's id, 0 when
    /// it was not stored.
    fn stored(
        &mut self,
        hook: &str,
        args: &Json,
        schedule: Schedule,
        group: &str,
        unique: bool,
        priority: i64,
    ) -> Result<i64, String> {
        if !matches!(args, Json::Array(_)) {
            return Err(
                "ActionScheduler_Action::__construct(): Argument #2 ($args) must be of type array"
                    .into(),
            );
        }
        let action = Action {
            kind: Kind::Pending,
            hook: hook.into(),
            args: args.clone(),
            schedule,
            group: group.into(),
            priority: clamp(priority),
        };
        self.create(action, unique).map_err(Thrown::message)
    }

    /// `as_enqueue_async_action()`.
    pub fn as_enqueue_async_action(
        &mut self,
        hook: &str,
        args: &Json,
        group: &str,
        unique: bool,
        priority: i64,
    ) -> Result<i64, String> {
        let pre = [
            hook.into(),
            args.value(),
            group.into(),
            Value::Int(priority),
            Value::Bool(unique),
        ];
        if let Some(id) = self.pre("pre_as_enqueue_async_action", &pre) {
            return Ok(id);
        }
        self.stored(hook, args, Schedule::Null, group, unique, priority)
    }

    /// `as_schedule_single_action()`.
    pub fn as_schedule_single_action(
        &mut self,
        timestamp: i64,
        hook: &str,
        args: &Json,
        group: &str,
        unique: bool,
        priority: i64,
    ) -> Result<i64, String> {
        let pre = [
            Value::Int(timestamp),
            hook.into(),
            args.value(),
            group.into(),
            Value::Int(priority),
            Value::Bool(unique),
        ];
        if let Some(id) = self.pre("pre_as_schedule_single_action", &pre) {
            return Ok(id);
        }
        self.stored(
            hook,
            args,
            Schedule::Simple(timestamp),
            group,
            unique,
            priority,
        )
    }

    /// `as_schedule_recurring_action()`: a single action for an interval of
    /// 0.
    #[allow(clippy::too_many_arguments)]
    pub fn as_schedule_recurring_action(
        &mut self,
        timestamp: i64,
        interval: i64,
        hook: &str,
        args: &Json,
        group: &str,
        unique: bool,
        priority: i64,
    ) -> Result<i64, String> {
        let pre = [
            Value::Int(timestamp),
            Value::Int(interval),
            hook.into(),
            args.value(),
            group.into(),
            Value::Int(priority),
            Value::Bool(unique),
        ];
        if let Some(id) = self.pre("pre_as_schedule_recurring_action", &pre) {
            return Ok(id);
        }
        let schedule = match interval {
            0 => Schedule::Simple(timestamp),
            interval => Schedule::Interval {
                date: timestamp,
                first: timestamp,
                recurrence: Recurrence::Int(interval),
            },
        };
        self.stored(hook, args, schedule, group, unique, priority)
    }

    /// `as_schedule_cron_action()`: a single action for an empty
    /// expression; an expression that is not one fails, as PHP throws.
    #[allow(clippy::too_many_arguments)]
    pub fn as_schedule_cron_action(
        &mut self,
        timestamp: i64,
        expression: &str,
        hook: &str,
        args: &Json,
        group: &str,
        unique: bool,
        priority: i64,
    ) -> Result<i64, String> {
        let pre = [
            Value::Int(timestamp),
            expression.into(),
            hook.into(),
            args.value(),
            group.into(),
            Value::Int(priority),
            Value::Bool(unique),
        ];
        if let Some(id) = self.pre("pre_as_schedule_cron_action", &pre) {
            return Ok(id);
        }
        let schedule = match empty(expression) {
            true => Schedule::Simple(timestamp),
            false => {
                let cron = Cron::factory(expression).map_err(|error| error.message)?;
                let date = cron
                    .next_run(timestamp, true)
                    .map_err(|error| error.message)?;
                let first = timestamp - timestamp.rem_euclid(60);
                Schedule::Cron { date, first, cron }
            }
        };
        self.stored(hook, args, schedule, group, unique, priority)
    }

    /// `as_unschedule_action()`: the action canceled, if any.
    pub fn as_unschedule_action(
        &mut self,
        hook: &str,
        args: &Json,
        group: &str,
    ) -> Result<Option<i64>, String> {
        let query = Query {
            hook: hook.into(),
            status: vec![PENDING.to_string()],
            group: group.into(),
            args: if matches!(args, Json::Array(_)) {
                args.clone()
            } else {
                Json::Null
            },
            ..Query::default()
        };
        let Some(id) = self.query_action(&query) else {
            return Ok(None);
        };
        match self.cancel(id) {
            Ok(()) => Ok(Some(id)),
            Err(Thrown::Exception(message)) => {
                let text = translated(
                    "Caught exception while cancelling action \"%1$s\": %2$s",
                    &[hook, &message],
                );
                self.log(id, &text).map_err(Thrown::message)?;
                Ok(None)
            }
            Err(error) => Err(error.message()),
        }
    }

    /// `as_unschedule_all_actions()`.
    pub fn as_unschedule_all_actions(
        &mut self,
        hook: &str,
        args: &Json,
        group: &str,
    ) -> Result<(), String> {
        if no_args(args) && empty(hook) != empty(group) {
            return self.bulk_cancel(hook, group).map_err(Thrown::message);
        }
        while self.as_unschedule_action(hook, args, group)?.is_some() {}
        Ok(())
    }

    /// `as_next_scheduled_action()`; `Json::Null` for any arguments.
    pub fn as_next_scheduled_action(
        &mut self,
        hook: &str,
        args: &Json,
        group: &str,
    ) -> Result<Next, String> {
        let mut query = Query {
            hook: hook.into(),
            group: group.into(),
            args: if matches!(args, Json::Array(_)) {
                args.clone()
            } else {
                Json::Null
            },
            status: vec![RUNNING.to_string()],
            ..Query::default()
        };
        if self.query_action(&query).is_some() {
            return Ok(Next::Undated);
        }
        query.status = vec![PENDING.to_string()];
        let Some(id) = self.query_action(&query) else {
            return Ok(Next::None);
        };
        let action = now()
            .and_then(|now| self.fetch(id, now))
            .map_err(Thrown::message)?;
        Ok(action.schedule.date().map_or(Next::Undated, Next::At))
    }

    /// `as_has_scheduled_action()`; `Json::Null` for any arguments.
    pub fn as_has_scheduled_action(&mut self, hook: &str, args: &Json, group: &str) -> bool {
        let query = Query {
            hook: hook.into(),
            status: vec![RUNNING.to_string(), PENDING.to_string()],
            group: group.into(),
            orderby: "none".into(),
            args: args.clone(),
            ..Query::default()
        };
        self.query_action(&query).is_some()
    }

    /// `as_get_scheduled_actions( $args, 'ids' )`.
    pub fn as_get_scheduled_actions(&mut self, query: &Query) -> Vec<i64> {
        self.query_actions(query)
    }

    /// `ActionScheduler::store()->fetch_action( $id )`.
    pub fn fetch_action(&mut self, id: i64) -> Result<Action, String> {
        now()
            .and_then(|now| self.fetch(id, now))
            .map_err(Thrown::message)
    }
}
