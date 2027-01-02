// SPDX-License-Identifier: AGPL-3.0-or-later

//! The blocks ported and the assets their `block.json` names, with the
//! handles `register_block_style_handle()` and `register_block_script_handle()`
//! give the files.

/// A block whose `style` is one file of its folder.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Block {
    /// Its name.
    pub name: &'static str,
    /// `get_label()`, the name its disabled notice shows.
    pub label: &'static str,
    /// The handle of its stylesheet: `-style`, with the place of the file
    /// in a `style` list from the second on.
    pub style: &'static str,
    /// Its stylesheet, in the package's `public/`.
    pub src: &'static str,
}

/// `getwid/media-text-slider`, whose `style` lists `animate`, `slick`,
/// `slick-theme` and its file, fourth.
pub const SLIDER: Block = Block {
    name: "getwid/media-text-slider",
    label: "Media & Text Slider",
    style: "getwid-media-text-slider-style-4",
    src: "assets/blocks/media-text-slider/media-text-slider/style-index.css",
};

/// `getwid/testimonial`.
pub const TESTIMONIAL: Block = Block {
    name: "getwid/testimonial",
    label: "Testimonial",
    style: "getwid-testimonial-style",
    src: "assets/blocks/testimonial/style-index.css",
};

/// `getwid/banner`.
pub const BANNER: Block = Block {
    name: "getwid/banner",
    label: "Banner",
    style: "getwid-banner-style",
    src: "assets/blocks/banner/style-index.css",
};

/// The slider's `viewScript` file, third in its list after `jquery` and
/// `slick`, with the dependencies and version of its `view.asset.php`.
pub const SLIDER_VIEW: (&str, &str, &str) = (
    "getwid-media-text-slider-view-script-3",
    "assets/blocks/media-text-slider/media-text-slider/view.js",
    "d8ca71cc1ae7f7abeaec",
);

/// The stylesheets `ScriptsManager::enqueue_block_assets()` registers that
/// the slider's `style` names, in the order registered: handle, file and
/// version.
pub const VENDOR_STYLES: [(&str, &str, &str); 3] = [
    ("slick", "vendors/slick/slick/slick.min.css", "1.9.0"),
    (
        "slick-theme",
        "vendors/slick/slick/slick-theme.min.css",
        "1.9.0",
    ),
    ("animate", "vendors/animate.css/animate.min.css", "3.7.0"),
];

/// The same in the order the slider's `style` lists them.
pub const SLIDER_STYLES: [(&str, &str, &str); 3] =
    [VENDOR_STYLES[2], VENDOR_STYLES[0], VENDOR_STYLES[1]];

/// Every block Getwid 3.0.4 registers, in the order `BlocksManager`
/// includes them: its name and `get_label()`, then whether
/// `can_be_disabled()`, which the post template parts are not. Each has its
/// `<name>::disabled` setting; the settings screen lists those that can be
/// disabled.
pub const REGISTERED: [(&str, &str, bool); 58] = [
    ("getwid/ai-text", "AI Assistant", true),
    ("getwid/anchor", "Anchor", true),
    ("getwid/accordion", "Accordion", true),
    ("getwid/advanced-heading", "Advanced Heading", true),
    ("getwid/advanced-spacer", "Advanced Spacer", true),
    ("getwid/banner", "Banner", true),
    ("getwid/button-group", "Button Group", true),
    ("getwid/circle-progress-bar", "Circular Progress Bar", true),
    ("getwid/counter", "Counter", true),
    ("getwid/custom-post-type", "Custom Post Type", true),
    ("getwid/icon-box", "Icon Box", true),
    ("getwid/icon", "Icon", true),
    ("getwid/image-box", "Image Box", true),
    ("getwid/images-slider", "Image Slider", true),
    ("getwid/images-stack", "Image Stack Gallery", true),
    ("getwid/instagram", "Instagram", true),
    ("getwid/map", "Google Maps", true),
    ("getwid/media-text-slider", "Media & Text Slider", true),
    ("getwid/person", "Person", true),
    ("getwid/post-carousel", "Post Carousel", true),
    ("getwid/post-slider", "Post Slider", true),
    ("getwid/price-box", "Price Box", true),
    ("getwid/price-list", "Price List", true),
    ("getwid/progress-bar", "Progress Bar", true),
    ("getwid/recent-posts", "Recent Posts", true),
    ("getwid/section", "Section", true),
    ("getwid/social-links", "Social Links", true),
    ("getwid/tabs", "Tabs", true),
    ("getwid/testimonial", "Testimonial", true),
    ("getwid/toggle", "Toggle", true),
    ("getwid/table-of-contents", "Table of Contents", true),
    ("getwid/video-popup", "Video Popup", true),
    ("getwid/image-hotspot", "Image Hotspot", true),
    ("getwid/countdown", "Countdown", true),
    ("getwid/template-library", "Template Library", true),
    ("getwid/contact-form", "Contact Form", true),
    ("getwid/mailchimp", "Mailchimp", true),
    ("getwid/content-timeline", "Content Timeline", true),
    ("getwid/table", "Table", true),
    ("getwid/content-slider", "Content Slider", true),
    ("getwid/template-post-title", "Title", false),
    (
        "getwid/template-post-featured-image",
        "Featured Image",
        false,
    ),
    ("getwid/template-post-content", "Content", false),
    ("getwid/template-post-link", "Link", false),
    ("getwid/template-post-button", "Button", false),
    ("getwid/template-post-author", "Author", false),
    ("getwid/template-post-categories", "Categories", false),
    ("getwid/template-post-comments", "Comments", false),
    ("getwid/template-post-tags", "Tags", false),
    ("getwid/template-post-date", "Date", false),
    (
        "getwid/template-post-featured-background-image",
        "Background Featured Image",
        false,
    ),
    ("getwid/template-post-meta", "Meta", false),
    ("getwid/template-post-custom-field", "Custom Field", false),
    ("getwid/template-post-layout-helper", "Layout", false),
    (
        "getwid/template-acf-background-image",
        "ACF Background Image",
        false,
    ),
    ("getwid/template-acf-image", "ACF Image", false),
    ("getwid/template-acf-select", "ACF Select", false),
    ("getwid/template-acf-wysiwyg", "ACF Wysiwyg", false),
];
