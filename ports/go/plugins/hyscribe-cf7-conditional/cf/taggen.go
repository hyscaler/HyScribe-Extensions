// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

// GroupGenerator is the Conditional group tag generator's ID, which names its
// dialog `tag-generator-panel-group` in Contact Form 7's editor.
const GroupGenerator = "group"

// GroupDialog is what wpcf7cf_tag_generator_group() prints into the
// generator's dialog: the hidden field type, the group's name, its
// clear_on_hide and inline options, Contact Form 7's class attribute and
// insert box (as WordPress 7.2's wp_kses() leaves the formatter's markup),
// the hidden content and the mail-tag tip, whose tags the original's admin
// script fills in.
const GroupDialog = `<header class="description-box">
	<h3>Conditional group form-tag generator</h3>

	<p>Generates the opening and closing form-tag for a Conditional group.</p>
</header>

<div class="control-box">
	<fieldset style="display:none;">
		<legend id="tag-generator-panel-group-type-legend">Field type</legend>

		<select data-tag-part="basetype" aria-labelledby="tag-generator-panel-group-type-legend"><option value="group">Conditional group</option></select>

	</fieldset>

    <fieldset>
        <legend id="tag-generator-panel-group-name-legend">Group name</legend>
        <input type="text" data-tag-part="name" pattern="[A-Za-z][A-Za-z0-9_\-]*" aria-labelledby="tag-generator-panel-group-name-legend">
    </fieldset>

    
    <fieldset>
		<legend id="tag-generator-panel-group-type-legend">Options</legend>
		<label>
			<input type="checkbox" data-tag-part="option" data-tag-option="clear_on_hide" />
			<strong>clear_on_hide</strong> (clear inner fields when this group is hidden)
		</label>
        <br>
		<label>
			<input type="checkbox" data-tag-part="option" data-tag-option="inline" />
			<strong>inline</strong> (use &lt;span&gt; instead of &lt;div&gt;)
		</label>
        	</fieldset>

    <fieldset>
	<legend id="tag-generator-panel-group-class-legend">Class attribute</legend>
	<input type="text" data-tag-part="option" data-tag-option="class:" pattern="[A-Za-z0-9_\-\s]*" aria-labelledby="tag-generator-panel-group-class-legend" />
</fieldset>

    <input type="hidden" value="…" data-tag-part="content" />
</div>

<footer class="insert-box">
	<div class="flex-container"><input aria-label="The form-tag to be inserted into the form template" class="code selectable" data-tag-part="tag" readonly="readonly" type="text"> <button class="button button-primary" data-taggen="insert-tag" type="button">Insert Tag</button>
</div>	<p class="mail-tag-tip">To show conditional information in the email, put it between <strong data-tag-part="mail-tag">[group-455]</strong> and <strong data-tag-part="mail-tag-closed">[/group-455]</strong> in the email template.</p>
</footer>
`

// AddTagGenerator is wpcf7cf_add_tag_generator_group() of the generators the
// Contact Forms port hands hyscribe_wpcf7_tag_generators: the Conditional
// group added after them, version 2, with the markup its callback prints as
// `content`, one added again keeping its place as WPCF7_TagGenerator::add()
// keeps it.
func AddTagGenerator(generators *Array) {
	g := NewArray()
	g.Set("title", Str("Conditional group"))
	g.Set("version", Str("2"))
	g.Set("content", Str(GroupDialog))
	generators.Set(GroupGenerator, ArrV(g))
}
