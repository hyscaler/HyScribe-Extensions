// SPDX-License-Identifier: AGPL-3.0-or-later

//! The tree libxml2 2.9.14 builds for `DOMDocument::loadXML()` (with
//! namespaces, no DTD, entities not substituted beyond the predefined
//! ones) and the bytes `saveXML()` writes for it, for documents in UTF-8.
//! Depth, name and value limits are libxml2's without `LIBXML_PARSEHUGE`.

mod parse;
mod save;

pub(crate) use parse::{Blanks, parse};
pub(crate) use save::save;

pub(crate) const XLINK: &str = "http://www.w3.org/1999/xlink";
pub(crate) const XML_NAMESPACE: &str = "http://www.w3.org/XML/1998/namespace";

/// A node's index in [`Doc::nodes`]; the document node is 0.
pub(crate) type Id = usize;

/// A parsed document: its nodes, its namespaces and its XML declaration.
pub(crate) struct Doc {
    pub(crate) nodes: Vec<Node>,
    /// Every namespace a node refers to; 0 is the predefined `xml` one.
    pub(crate) namespaces: Vec<Namespace>,
    pub(crate) encoding: Option<String>,
    pub(crate) standalone: Option<bool>,
}

pub(crate) struct Node {
    pub(crate) parent: Option<Id>,
    pub(crate) first: Option<Id>,
    pub(crate) last: Option<Id>,
    pub(crate) prev: Option<Id>,
    pub(crate) next: Option<Id>,
    pub(crate) kind: Kind,
}

pub(crate) enum Kind {
    Document,
    Element(Box<Element>),
    Text(String),
    CData(String),
    /// A comment or processing instruction.
    Other,
}

/// libxml2's `xmlNs`: a prefix (none for the default namespace) and its URI.
pub(crate) struct Namespace {
    pub(crate) prefix: Option<String>,
    pub(crate) uri: String,
}

/// An element. With a prefix that no declaration binds, libxml2 keeps the
/// whole qualified name as the name and no namespace; so do attributes.
pub(crate) struct Element {
    pub(crate) name: String,
    pub(crate) namespace: Option<usize>,
    /// Its namespace declarations, in document order.
    pub(crate) declarations: Vec<usize>,
    pub(crate) attributes: Vec<Attribute>,
}

#[derive(Clone)]
pub(crate) struct Attribute {
    pub(crate) name: String,
    pub(crate) namespace: Option<usize>,
    pub(crate) value: String,
}

impl Doc {
    pub(crate) fn element(&self, id: Id) -> Option<&Element> {
        self.nodes.get(id).and_then(|node| match &node.kind {
            Kind::Element(element) => Some(&**element),
            _ => None,
        })
    }

    pub(crate) fn element_mut(&mut self, id: Id) -> Option<&mut Element> {
        self.nodes
            .get_mut(id)
            .and_then(|node| match &mut node.kind {
                Kind::Element(element) => Some(&mut **element),
                _ => None,
            })
    }

    pub(crate) fn node(&self, id: Id) -> Option<&Node> {
        self.nodes.get(id)
    }

    /// The document's element, the root.
    pub(crate) fn root(&self) -> Option<Id> {
        self.children(0)
            .find(|&child| self.element(child).is_some())
    }

    pub(crate) fn children(&self, id: Id) -> impl Iterator<Item = Id> + '_ {
        std::iter::successors(self.node(id).and_then(|node| node.first), |&child| {
            self.node(child).and_then(|node| node.next)
        })
    }

    /// The namespace URI, if any.
    pub(crate) fn uri(&self, namespace: Option<usize>) -> Option<&str> {
        namespace
            .and_then(|index| self.namespaces.get(index))
            .map(|namespace| namespace.uri.as_str())
    }

    pub(crate) fn prefix(&self, namespace: Option<usize>) -> Option<&str> {
        namespace
            .and_then(|index| self.namespaces.get(index))
            .and_then(|namespace| namespace.prefix.as_deref())
    }

    /// DOM's `nodeName` of an element or attribute: its prefix and name.
    pub(crate) fn qualified(&self, namespace: Option<usize>, name: &str) -> String {
        match self.prefix(namespace) {
            Some(prefix) => format!("{prefix}:{name}"),
            None => name.to_owned(),
        }
    }

    /// Takes a node out of the tree; its subtree goes with it.
    pub(crate) fn unlink(&mut self, id: Id) {
        let Some(node) = self.nodes.get_mut(id) else {
            return;
        };
        let (parent, prev, next) = (node.parent.take(), node.prev.take(), node.next.take());
        if let Some(prev) = prev.and_then(|prev| self.nodes.get_mut(prev)) {
            prev.next = next;
        } else if let Some(parent) = parent.and_then(|parent| self.nodes.get_mut(parent)) {
            parent.first = next;
        }
        if let Some(next) = next.and_then(|next| self.nodes.get_mut(next)) {
            next.prev = prev;
        } else if let Some(parent) = parent.and_then(|parent| self.nodes.get_mut(parent)) {
            parent.last = prev;
        }
    }

    /// Adds a node as `parent`'s last child, or before `before`.
    pub(crate) fn insert(&mut self, parent: Id, kind: Kind, before: Option<Id>) -> Id {
        let id = self.nodes.len();
        let prev = match before {
            Some(before) => self.node(before).and_then(|node| node.prev),
            None => self.node(parent).and_then(|node| node.last),
        };
        self.nodes.push(Node {
            parent: Some(parent),
            first: None,
            last: None,
            prev,
            next: before,
            kind,
        });
        match prev.and_then(|prev| self.nodes.get_mut(prev)) {
            Some(prev) => prev.next = Some(id),
            None => {
                if let Some(parent) = self.nodes.get_mut(parent) {
                    parent.first = Some(id);
                }
            }
        }
        match before.and_then(|before| self.nodes.get_mut(before)) {
            Some(before) => before.prev = Some(id),
            None => {
                if let Some(parent) = self.nodes.get_mut(parent) {
                    parent.last = Some(id);
                }
            }
        }
        id
    }

    /// The nodes under `id` in document order, skipping the subtree of a
    /// node `visit` takes out (`walkNodes()` with removal).
    pub(crate) fn walk(&mut self, id: Id, mut visit: impl FnMut(&mut Self, Id)) {
        let mut next = self.node(id).and_then(|node| node.first);
        while let Some(current) = next {
            let (following, parent) = self
                .node(current)
                .map_or((None, None), |node| (node.next, node.parent));
            visit(self, current);
            let node = self.node(current);
            next = match node.and_then(|node| node.first) {
                Some(first) if node.is_some_and(|node| node.parent.is_some()) => Some(first),
                _ => following.or_else(|| self.climb(parent, id)),
            };
        }
    }

    /// The next sibling of `up` or of its nearest ancestor below `top`.
    fn climb(&self, mut up: Option<Id>, top: Id) -> Option<Id> {
        while let Some(ancestor) = up.filter(|&ancestor| ancestor != top) {
            let node = self.node(ancestor)?;
            if node.next.is_some() {
                return node.next;
            }
            up = node.parent;
        }
        None
    }
}

impl Element {
    /// `hasAttribute()`/`getAttribute()` of a name with no prefix: the
    /// attribute of that name in no namespace.
    pub(crate) fn plain(&self, name: &str) -> Option<&Attribute> {
        self.attributes
            .iter()
            .find(|attribute| attribute.namespace.is_none() && attribute.name == name)
    }
}

#[cfg(test)]
mod tests;
