# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Writes the inputs of the PHP goldens: register-cases.tsv (stored options),
# strings.tsv (text for the helper functions), save-cases.tsv (submitted
# forms) and import-cases.tsv. Seeded, so a run repeats. Run as
# `python3 -I cases.py <folder>`.
import json
import random
import sys
from pathlib import Path

out = Path(sys.argv[1])
rng = random.Random(1193)


def dump(value):
    return json.dumps(value, ensure_ascii=False, separators=(",", ":"))


POST_TYPE = {
    "name": "movie",
    "label": "Movies",
    "singular_label": "Movie",
    "description": "Films I like",
    "public": "true",
    "publicly_queryable": "true",
    "show_ui": "true",
    "show_in_nav_menus": "true",
    "delete_with_user": "false",
    "show_in_rest": "true",
    "rest_base": "",
    "rest_controller_class": "",
    "rest_namespace": "",
    "has_archive": "false",
    "has_archive_string": "",
    "exclude_from_search": "false",
    "capability_type": "post",
    "hierarchical": "false",
    "can_export": "true",
    "rewrite": "true",
    "rewrite_slug": "",
    "rewrite_withfront": "true",
    "query_var": "true",
    "query_var_slug": "",
    "menu_position": "",
    "show_in_menu": "true",
    "show_in_menu_string": "",
    "menu_icon": "",
    "register_meta_box_cb": "",
    "supports": ["title", "editor", "thumbnail"],
    "taxonomies": ["category"],
    "labels": {
        "menu_name": "",
        "all_items": "",
        "add_new": "Add movie",
        "add_new_item": "",
        "edit_item": "",
        "new_item": "",
        "view_item": "",
        "view_items": "",
        "search_items": "",
        "not_found": "",
        "not_found_in_trash": "",
        "parent": "Parent Movie:",
    },
    "custom_supports": "",
    "enter_title_here": "",
}

TAXONOMY = {
    "name": "genre",
    "label": "Genres",
    "singular_label": "Genre",
    "description": "",
    "public": "true",
    "publicly_queryable": "true",
    "hierarchical": "false",
    "show_ui": "true",
    "show_in_menu": "true",
    "show_in_nav_menus": "true",
    "query_var": "true",
    "query_var_slug": "",
    "rewrite": "true",
    "rewrite_slug": "",
    "rewrite_withfront": "1",
    "rewrite_hierarchical": "0",
    "show_admin_column": "false",
    "show_in_rest": "true",
    "show_tagcloud": "true",
    "sort": "false",
    "show_in_quick_edit": "",
    "rest_base": "",
    "rest_controller_class": "",
    "rest_namespace": "",
    "labels": {
        "menu_name": "",
        "all_items": "",
        "edit_item": "",
        "view_item": "",
        "update_item": "",
        "add_new_item": "",
        "new_item_name": "",
        "parent_item": "",
        "parent_item_colon": "",
        "search_items": "",
        "popular_items": "",
        "separate_items_with_commas": "",
        "add_or_remove_items": "",
        "choose_from_most_used": "",
        "not_found": "",
        "no_terms": "",
        "items_list_navigation": "",
        "items_list": "",
        "back_to_items": "",
    },
    "meta_box_cb": "",
    "default_term": "",
    "object_types": ["movie"],
}

SCALARS = [
    "true", "false", "0", "1", "", "yes", " ", "TRUE", "0.0", "00", "a, b",
    0, 1, 7, True, False, None, "slug-x", "x,y,z", "12abc", "1e2", "-4", "  9",
    "Ünï & <b>", "it's", 'say "hi"', "a/b", "100000000000000000000", "none",
    "YARPP", "yarpp, title", "title,,editor , ", "a,b,c", "0,x", ",,", "false,0",
]
ARRAYS = [[], ["x"], {"k": "v"}, ["title", "none"], [["n"]]]


def entry(base, **changes):
    """An entry as the cases file spells it: the base and what differs."""
    which = "post_type" if base is POST_TYPE else "taxonomy"
    remove = [key for key, new in changes.items() if new is ...]
    given = {key: new for key, new in changes.items() if new is not ...}
    return {"@base": which, "@set": given, "@remove": remove}


def keyed(base, value):
    return {base["name"]: value}


rows = []


def add(label, post_types=None, taxonomies=None):
    rows.append(
        (
            label,
            dump(post_types) if post_types is not None else "-",
            dump(taxonomies) if taxonomies is not None else "-",
        )
    )


add("plain", keyed(POST_TYPE, POST_TYPE), keyed(TAXONOMY, TAXONOMY))
add("empty", {}, {})
add("lists", [], [])
for base, kind in ((POST_TYPE, "post_types"), (TAXONOMY, "taxonomies")):
    for key in list(base):
        values = list(SCALARS) + [["x"], {"k": "v"}, 1.5, 0.0]
        if key in ("supports", "taxonomies", "labels", "object_types"):
            values += ARRAYS + [["x", 1.5], {"k": 1.5}]
        for n, value in enumerate(values):
            changed = entry(base, **{key: value})
            args = {kind: keyed(base, changed)}
            add(f"{kind}.{key}.{n}", args.get("post_types"), args.get("taxonomies"))
        removed = entry(base, **{key: ...})
        args = {kind: keyed(base, removed)}
        add(f"{kind}.{key}.removed", args.get("post_types"), args.get("taxonomies"))
    for key in ("labels", "supports"):
        if key not in base:
            continue
    for n, value in enumerate(ARRAYS):
        for key in ("label", "singular_label", "description", "name", "custom_supports"):
            if key in base:
                changed = entry(base, **{key: value})
                args = {kind: keyed(base, changed)}
                add(f"{kind}.{key}.array{n}", args.get("post_types"), args.get("taxonomies"))
for n in range(80):
    for base, kind in ((POST_TYPE, "post_types"), (TAXONOMY, "taxonomies")):
        changed = json.loads(json.dumps(base))
        for key in rng.sample(sorted(base), rng.randint(1, 8)):
            if key in ("labels",):
                changed[key] = {
                    k: rng.choice(["", "Lbl", "A&amp;B", 0, "0", None])
                    for k in rng.sample(sorted(base[key]), rng.randint(1, 6))
                }
            elif key in ("supports", "taxonomies", "object_types"):
                changed[key] = rng.sample(
                    ["title", "editor", "none", "author", "category", "x", "post_tag"],
                    rng.randint(0, 4),
                )
            elif key != "name":
                changed[key] = rng.choice(SCALARS)
        diff = {k: v for k, v in changed.items() if v != base[k]}
        gone = [k for k in base if k not in changed]
        args = {kind: keyed(base, {"@base": "post_type" if base is POST_TYPE else "taxonomy", "@set": diff, "@remove": gone})}
        add(f"{kind}.random.{n}", args.get("post_types"), args.get("taxonomies"))
add(
    "several",
    {
        "movie": entry(POST_TYPE),
        "book2": entry(POST_TYPE, name="book2", label="Books", hierarchical="true"),
        "a-very-long-post-type-name": entry(POST_TYPE, name="a-very-long-post-type-name"),
        "7": entry(POST_TYPE, name=7),
    },
    {
        "genre": entry(TAXONOMY),
        "tag2": entry(TAXONOMY, name="tag2", object_types=["movie", "book2"]),
        "n" * 40: entry(TAXONOMY, name="n" * 40),
    },
)
for n, (supports, custom) in enumerate([("title", "x"), ({"k": "title"}, "x"), (None, "x,y"), (["title"], "x,y"), ({"5": "title", "k": "x"}, "y"), ({"-3": "a"}, "y"), ({"007": "a", "9223372036854775807": "b"}, "y")]):
    add(f"supports-custom.{n}", keyed(POST_TYPE, entry(POST_TYPE, supports=supports, custom_supports=custom)))
add("not-objects", {"a": "string", "b": 5, "c": None, "d": [1, 2]}, {"a": "string", "b": 5})
(out / "base.json").write_text(dump({"post_type": POST_TYPE, "taxonomy": TAXONOMY}) + "\n", encoding="utf-8")
(out / "register-cases.tsv").write_text(
    "".join(f"{a}\t{b}\t{c}\n" for a, b, c in rows), encoding="utf-8"
)
print(len(rows), "register cases")

# Strings for the helper functions.
ALPHABET = list("aZ09 '\"<>&;#x%\\/\t\n\r_-,.é€") + ["&amp;", "&#39;", "&#x27;", "&quot;", "&lt;", "&eacute;", "&#0;", "&#xD800;", "&apos;", "&hellip;", " ", "%20", "%zz", "&#65;", "&#x41;", "&AMP;", "&nbsp;", "\x00", "\x1f", "\x7f", "😀"]
strings = [
    "", " ", "a", "Movie", "movie_night", "a&amp;b", "&#39;", "&#039;", "&#x27;", "&quot;x&quot;",
    "&apos;", "&eacute;&hellip;&nbsp;&copy;", "<b>x</b><script>y</script>", "%20%2f%zz", "été",
    "tab\tnew\nline\r", "  two  spaces ", "back\\slash", "O'Reilly", 'He said "x"', "a/b", "&&amp;amp;",
    "&#0;&#1;&#xD800;&#x110000;&#65;&#x41;", "x&unknown;y", "&amp", "&#", "&#x", "  ", "😀",
    "12abc", "  9", "1e3", "1.9", "-5.5e1", "0x1A", "9999999999999999999999", "-9999999999999999999999", ".5", "5.", "+7",
    "1e1000", "1e", "1e+", "2e-x", "&#99999999999999999999;", "&#x99999999999999999;", "&#x;", "&;", "&#;", "abc", "1_000", "\n 5", "9223372036854775807", "9223372036854775808", "-9223372036854775808", "1E+2", "0e5", "  -0 ",
    "Hello World", "hello_world-foo bar", "snake_case_name", "ÀB_é",
]
for _ in range(500):
    strings.append("".join(rng.choice(ALPHABET) for _ in range(rng.randint(1, 10))))
(out / "strings.tsv").write_text(
    "".join(s.encode("utf-8").hex() + "\n" for s in strings), encoding="ascii"
)
print(len(strings), "strings")

# Saves, deletes and imports.
PT_FIELDS = {
    k: ("" if k not in ("name", "label", "singular_label", "public", "show_ui") else v)
    for k, v in POST_TYPE.items()
    if k not in ("supports", "taxonomies", "labels")
}
PT_FIELDS.update(
    {
        "name": "movie",
        "label": "Movies",
        "singular_label": "Movie",
        "description": "Films, <em>all</em> of them",
        "public": "true",
        "publicly_queryable": "true",
        "show_ui": "true",
        "show_in_nav_menus": "true",
        "delete_with_user": "false",
        "show_in_rest": "true",
        "has_archive": "false",
        "exclude_from_search": "false",
        "capability_type": "post",
        "hierarchical": "false",
        "can_export": "true",
        "rewrite": "true",
        "rewrite_withfront": "true",
        "query_var": "true",
        "show_in_menu": "true",
    }
)
FORM_PT = {
    "cpt_custom_post_type": PT_FIELDS,
    "cpt_labels": {"menu_name": "", "all_items": "", "add_new": "Add movie", "add_new_item": "", "parent": "Parent Movie:", "edit_item": ""},
    "cpt_supports": ["title", "editor", "thumbnail"],
    "cpt_addon_taxes": ["category"],
    "cpt_original": "",
    "cpt_type_status": "new",
    "cpt_submit": "Save",
}
TAX_FIELDS = {
    k: v for k, v in TAXONOMY.items() if k not in ("labels", "object_types")
}
TAX_FIELDS.update(
    {
        "name": "genre",
        "label": "Genres",
        "singular_label": "Genre",
        "description": "",
        "public": "true",
        "publicly_queryable": "true",
        "hierarchical": "false",
        "show_ui": "true",
        "show_in_menu": "true",
        "show_in_nav_menus": "true",
        "query_var": "true",
        "rewrite": "true",
        "rewrite_withfront": "1",
        "rewrite_hierarchical": "0",
        "show_admin_column": "false",
        "show_in_rest": "true",
        "show_tagcloud": "true",
        "sort": "false",
        "meta_box_cb": "",
        "default_term": "",
    }
)
FORM_TAX = {
    "cpt_custom_tax": TAX_FIELDS,
    "cpt_tax_labels": {"menu_name": "", "all_items": "", "edit_item": "Edit it", "parent_item": "", "not_found": ""},
    "cpt_post_types": ["movie"],
    "tax_original": "",
    "cpt_tax_status": "new",
    "cpt_submit": "Save",
}
VALS = ["", "0", "true", "false", "1", "  padded  ", "Ünï <b>x</b>", "it's \"q\"", "a&amp;b", "%41x",
        "x\ty\nz", "back\\slash", "UPPER", "a b", "A_b_c", "Foo,Bar", "false ", "FALSE", "slug/x"]
STORED = {"movie": json.loads(json.dumps(FORM_PT["cpt_custom_post_type"]) )}
STORED_PT = {"movie": {"name": "movie", "label": "Movies", "labels": {"parent_item_colon": "p"}}, "Film": {"name": "Film"}}
STORED_TAX = {"genre": {"name": "genre", "label": "Genres"}, "Topic": {"name": "Topic"}}

saves = []


def save(label, kind, stored, form):
    saves.append((label, kind, dump(stored) if stored is not None else "-", dump(form)))


def with_(form, section, **changes):
    value = json.loads(json.dumps(form))
    for key, new in changes.items():
        if new is ...:
            value[section].pop(key, None)
        else:
            value[section][key] = new
    return value


for form, section, kind, stored in (
    (FORM_PT, "cpt_custom_post_type", "pt", STORED_PT),
    (FORM_TAX, "cpt_custom_tax", "tax", STORED_TAX),
):
    save(f"{kind}.plain", kind, None, form)
    save(f"{kind}.stored", kind, stored, form)
    for key in form[section]:
        for n, val in enumerate(VALS[:3] + VALS[5:8] + ["UPPER"]):
            save(f"{kind}.{key}.{n}", kind, None, with_(form, section, **{key: val}))
        save(f"{kind}.{key}.removed", kind, None, with_(form, section, **{key: ...}))
        # An array description fails in the host's `wp_kses_post()`, before the save.
        for n, val in enumerate([] if key == "description" and kind == "pt" else [["a"], {"k": "v"}]):
            save(f"{kind}.{key}.array{n}", kind, None, with_(form, section, **{key: val}))
    labels = "cpt_labels" if kind == "pt" else "cpt_tax_labels"
    for key in list(form[labels]):
        for n, val in enumerate(VALS[:2] + VALS[5:9]):
            save(f"{kind}.label.{key}.{n}", kind, None, with_(form, labels, **{key: val}))
    for n, stored_bad in enumerate(["x", 5, True, [{"name": "Film"}]]):
        save(f"{kind}.stored-scalar.{n}", kind, stored_bad, form)
    status = "cpt_type_status" if kind == "pt" else "cpt_tax_status"
    original = "cpt_original" if kind == "pt" else "tax_original"
    for n, (name, orig, st) in enumerate([
        ("movie", "movie", "edit"), ("Movie", "Movie", "edit"), ("movie", "Movie", "edit"),
        ("film2", "movie", "edit"), ("film2", "", "new"), ("genre", "genre", "edit"), ("Topic", "Topic", "edit"),
        ("post", "post", "edit"), ("book", "", "new"), ("secret", "", "new"), ("sample-page", "", "new"),
        ("sample-page", "", "edit"), ("shelf", "", "new"), ("hidden", "", "new"), ("action", "", "new"), ("category", "", "new"), ("genre2", "genre", "edit"),
        ("1e1", "10", "edit"), ("it's", "", "new"), ("a\"b", "", "new"), ("x", "x", ""),
    ]):
        changed = json.loads(json.dumps(form))
        changed[section]["name"] = name
        changed[original] = orig
        changed[status] = st
        if st == "":
            del changed[status]
        for extra, ex in enumerate(({}, {"update_post_types" if kind == "pt" else "update_taxonomy": {"x": "1"}}, {"cpt_override_validation": "1"})):
            f = {**changed, **ex}
            save(f"{kind}.slug.{n}.{extra}", kind, stored, f)
    for n, val in enumerate(["false", "FALSE", "False", " false ", "true"]):
        if kind == "tax":
            save(f"tax.meta-box-cb.{n}", kind, None, with_(form, section, meta_box_cb=val))
    for n, val in enumerate([["a"], {"k": "v"}]):
        save(f"{kind}.original-array.{n}", kind, stored, {**form, original: val})
    save(f"{kind}.noarrays", kind, None, {section: form[section]})
    save(f"{kind}.nothing", kind, None, {})
    save(f"{kind}.scalar-section", kind, None, {section: "x"})
    save(f"{kind}.name-array", kind, None, with_(form, section, name=["a"]))
    save(f"{kind}.label-array", kind, None, with_(form, section, label=["a"]))
for n, sup in enumerate([[], ["none"], ["title", "none"], "title", ["a", "b"], {"k": "v"}]):
    save(f"pt.supports.{n}", "pt", None, {**FORM_PT, "cpt_supports": sup})
    save(f"pt.taxes.{n}", "pt", None, {**FORM_PT, "cpt_addon_taxes": sup})
    save(f"tax.types.{n}", "tax", None, {**FORM_TAX, "cpt_post_types": sup})
for n, name in enumerate(["movie", "Movie", "film", "", "0", "it's", "x y", "movie ", "book", "shelf", "secret", "hidden"]):
    for kind, stored, field in (("ptdel", STORED_PT, "cpt_custom_post_type"), ("taxdel", STORED_TAX, "cpt_custom_tax")):
        save(f"{kind}.{n}", kind, stored, {field: {"name": name}})
        save(f"{kind}.none.{n}", kind, None, {field: {"name": name}})
    save(f"ptdel.string.{n}", "ptdel", STORED_PT, {"cpt_custom_post_type": name})
    save(f"taxdel.string.{n}", "taxdel", STORED_TAX, {"cpt_custom_tax": name})
for n, stored_bad in enumerate(["x", 5]):
    save(f"ptdel.stored-scalar.{n}", "ptdel", stored_bad, {"cpt_custom_post_type": {"name": "movie"}})
    save(f"taxdel.stored-scalar.{n}", "taxdel", stored_bad, {"cpt_custom_tax": {"name": "genre"}})
save("ptdel.nothing", "ptdel", STORED_PT, {})
save("taxdel.nothing", "taxdel", STORED_TAX, {})
(out / "save-cases.tsv").write_text(
    "".join("\t".join(r) + "\n" for r in saves), encoding="utf-8"
)
print(len(saves), "save cases")

# Imports: the texts the two import boxes hold, `-` for a box left out.
def export_text(value):
    return json.dumps(value, ensure_ascii=True)


EXPORTED = {"movie": {"name": "movie", "label": "Movies", "description": "Fil\\'ms &amp; <b>x</b> \\\"q\\\" é/ü", "labels": {"parent_item_colon": "Parent"}, "supports": ["title"]}}
EXPORTED_TAX = {"genre": {"name": "genre", "label": "Genres", "description": "A &lt;g&gt; \\\\ slash/", "object_types": ["movie"], "labels": []}}
imports = [
    ("types", export_text(EXPORTED), "-"),
    ("taxes", "-", export_text(EXPORTED_TAX)),
    ("both", export_text(EXPORTED), export_text(EXPORTED_TAX)),
    ("padded", "  " + export_text(EXPORTED) + "  ", "-"),
    ("delete-types", '{""}', "-"),
    ("delete-taxes", "-", '{""}'),
    ("delete-both", '{""}', '{""}'),
    ("delete-and-import", '{""}', export_text(EXPORTED_TAX)),
    ("nothing", "-", "-"),
    ("empty-box", "", ""),
    ("not-json", "not json", "-"),
    ("not-json-both", "x", "y"),
    ("zero", "0", "-"),
    ("string", '"x"', "-"),
    ("empty-array", "[]", "-"),
    ("empty-object", "{}", "-"),
    ("scalars", '{"a":5,"b":"x"}', "-"),
    ("tax-not-json", "-", "not json"),
    ("tax-zero", "-", "0"),
    ("nested", '{"movie":{"name":"movie","labels":{"a":{"b":"c"}}}}', "-"),
]
(out / "import-cases.tsv").write_text(
    "".join("\t".join(r) + "\n" for r in imports), encoding="utf-8"
)
print(len(imports), "import cases")

# The Tools screen: the tab and the stored options.
tools = [
    ("pt-none", "post_types", "-", "-"),
    ("pt-stored", "post_types", dump(json.loads(dump({"movie": {"name": "movie", "label": "Movies", "description": "It's <b>bold</b> &amp; \"q\" / é €", "labels": []}}))), "-"),
    ("tax-none", "taxonomies", "-", "-"),
    ("tax-stored", "taxonomies", "-", dump({"genre": {"name": "genre", "label": "Genres", "description": "x &lt; y\\z", "object_types": ["movie"]}})),
    ("pt-both", "post_types", dump({"a": {"name": "a", "description": "plain"}, "b": {"name": "b", "description": "0"}}), dump({"t": {"name": "t"}})),
    ("pt-empty-array", "post_types", "[]", "[]"),
]
(out / "tools-cases.tsv").write_text(
    "".join("\t".join(r) + "\n" for r in tools), encoding="utf-8"
)
