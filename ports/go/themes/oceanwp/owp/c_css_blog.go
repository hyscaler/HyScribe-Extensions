// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/customizer/css-output/blog.php, translated by reference/transpile.py and checked by hand.

func cBlogGenerateCSS(output V) V {
	var blogArchiveContentColor, blogArchiveMetaColor, blogArchiveMetaHoverColor, blogArchiveMetaIconColor, blogArchiveReadmoreColor, blogArchiveReadmoreHoverColor, blogImageOverlayClr, blogPostMetaColor, blogPostMetaColorHover, blogPostTitleColor, blogPostTitleColorSetting, blogSingleContentLinkColor, blogSingleContentLinkColorHover, blogSinglePostTitleAuthorColor, blogSinglePostTitleAuthorColorSetting, blogSinglePostTitleBioColor, blogSinglePostTitleBioColorSetting, blogSinglePostTitleColor, blogSinglePostTitleColorSetting, blogSinglePostTitleMetaColor, blogSinglePostTitleMetaColorHvr, blogSinglePostTitleMetaColorSetting, blogSingleRelatedPostDateColor, blogSingleRelatedPostTitleColor, blogSingleRelatedPostTitleColorHover, blogTitleColor, blogTitleColorHover, blogTitleColorSetting, bsArchivesContentWidth, bsArchivesContentWidthUnit, bsArchivesSidebarsWidth, bsArchivesSidebarsWidthUnit, bsSingleContentWidth, bsSingleContentWidthUnit, bsSingleSidebarsWidth, bsSingleSidebarsWidthUnit, css, entriesLayout, infiniteScrollSpinnersColor, loadMoreBtnColor, loadMoreBtnColorHover, loadMoreBtnTextColor, loadMoreBtnTextColorHover, singleContentWidth, singleLayout, singlePostCoverOverlayClr, singlePostHeaderBgColor, singlePostMetaIconColor, singleTitleBgImageBreadcrumb, singleTitleBgImageSep, singleTitleBgImageTitle, themePostIconsColor, thumbnailCategoryColor, thumbnailCategoryHoverColor, thumbnailCommentsColor, thumbnailCommentsHoverColor, thumbnailDateColor, titleBreadcrumbPosition V
	// Layout.
	entriesLayout = mod("ocean_blog_archives_layout", S("right-sidebar"))
	singleLayout = mod("ocean_blog_single_layout", S("right-sidebar"))
	// Global vars.
	bsArchivesContentWidth = mod("ocean_blog_archives_both_sidebars_content_width", false)
	bsArchivesContentWidthUnit = mod("ocean_blog_archives_both_sidebars_content_width_unit", S("%"))
	bsArchivesSidebarsWidth = mod("ocean_blog_archives_both_sidebars_sidebars_width", false)
	bsArchivesSidebarsWidthUnit = mod("ocean_blog_archives_both_sidebars_sidebars_width_unit", S("%"))
	bsSingleContentWidth = mod("ocean_blog_single_both_sidebars_content_width", false)
	bsSingleContentWidthUnit = mod("ocean_blog_single_both_sidebars_content_width_unit", S("%"))
	bsSingleSidebarsWidth = mod("ocean_blog_single_both_sidebars_sidebars_width", false)
	bsSingleSidebarsWidthUnit = mod("ocean_blog_single_both_sidebars_sidebars_width_unit", S("%"))
	thumbnailCategoryColor = mod("ocean_blog_thumbnail_category_color", S("#13aff0"))
	thumbnailCategoryHoverColor = mod("ocean_blog_thumbnail_category_hover_color", S("#333333"))
	thumbnailCommentsColor = mod("ocean_blog_thumbnail_comments_color", S("#ababab"))
	thumbnailCommentsHoverColor = mod("ocean_blog_thumbnail_comments_hover_color", S("#13aff0"))
	thumbnailDateColor = mod("ocean_blog_thumbnail_date_color", S("#ababab"))
	infiniteScrollSpinnersColor = mod("ocean_blog_infinite_scroll_spinners_color", S("#333333"))
	titleBreadcrumbPosition = mod("ocean_blog_single_title_breadcrumb_position", S("center"))
	singleContentWidth = mod("ocean_blog_single_content_width", I(700))
	singlePostHeaderBgColor = mod("oceanwp_single_post_header_background", S("#e5e5e5"))
	singlePostCoverOverlayClr = mod("oceanwp_single_post_header_background_cover", S("#000000b3"))
	singlePostMetaIconColor = mod("oceanwp_single_post_meta_icon_clr", S("#000"))
	blogImageOverlayClr = mod("ocean_blog_image_overlay_color", S("rgba(0,0,0,.2)"))
	blogArchiveMetaColor = mod("ocean_blog_archive_meta_color", false)
	blogArchiveMetaHoverColor = mod("ocean_blog_archive_meta_hover_color", false)
	blogArchiveMetaIconColor = mod("ocean_theme_blog_posts_icons_color", false)
	themePostIconsColor = mod("ocean_theme_single_post_icons_color", S("#333333"))
	blogArchiveContentColor = mod("ocean_blog_archive_content_color", false)
	loadMoreBtnColor = mod("ocean_blog_load_more_button_color", false)
	loadMoreBtnColorHover = mod("ocean_blog_load_more_button_color_hover", false)
	loadMoreBtnTextColor = mod("ocean_blog_load_more_button_text_color", false)
	loadMoreBtnTextColorHover = mod("ocean_blog_load_more_button_text_color_hover", false)
	blogArchiveReadmoreColor = mod("ocean_blog_archive_readmore_color", false)
	blogArchiveReadmoreHoverColor = mod("ocean_blog_archive_readmore_hover_color", false)
	blogTitleColorSetting = mod("blog_entry_title_typography", false)
	blogTitleColor = cIf(blogTitleColorSetting.Isset("color"), blogTitleColorSetting.Get("color"), S("#333333"))
	blogTitleColorHover = mod("ocean_blog_archive_title_color_hover", S(""))
	singleTitleBgImageTitle = mod("ocean_blog_single_title_bg_image_title_color", false)
	singleTitleBgImageBreadcrumb = mod("ocean_blog_single_title_bg_image_breadcrumb_color", false)
	singleTitleBgImageSep = mod("ocean_blog_single_title_bg_image_separator_color", false)
	blogPostTitleColorSetting = mod("blog_post_title_typography", false)
	blogPostTitleColor = cIf(blogPostTitleColorSetting.Isset("color"), blogPostTitleColorSetting.Get("color"), S("#333333"))
	blogPostMetaColor = mod("blog_post_meta_color", S("#333333"))
	blogPostMetaColorHover = mod("blog_post_meta_color_hover", S(""))
	blogSingleContentLinkColor = mod("ocean_blog_single_content_link_color", S(""))
	blogSingleContentLinkColorHover = mod("ocean_blog_single_content_link_color_hover", S(""))
	blogSingleRelatedPostTitleColor = mod("ocean_blog_single_related_post_title_color", S(""))
	blogSingleRelatedPostTitleColorHover = mod("ocean_blog_single_related_post_title_color_hover", S(""))
	blogSingleRelatedPostDateColor = mod("ocean_blog_single_related_post_date_color", S(""))
	blogSinglePostTitleColorSetting = mod("single_post_title_typography", false)
	blogSinglePostTitleColor = cIf(blogSinglePostTitleColorSetting.Isset("color"), blogSinglePostTitleColorSetting.Get("color"), S("#333333"))
	blogSinglePostTitleMetaColorSetting = mod("single_post_meta_typography", false)
	blogSinglePostTitleMetaColor = cIf(blogSinglePostTitleMetaColorSetting.Isset("color"), blogSinglePostTitleMetaColorSetting.Get("color"), S("#333333"))
	blogSinglePostTitleMetaColorHvr = mod("single_post_meta_typography_color_hover", S("#333333"))
	blogSinglePostTitleAuthorColorSetting = mod("single_post_title_author_typography", false)
	blogSinglePostTitleAuthorColor = cIf(blogSinglePostTitleAuthorColorSetting.Isset("color"), blogSinglePostTitleAuthorColorSetting.Get("color"), S("#333333"))
	blogSinglePostTitleBioColorSetting = mod("single_post_title_author_bio_typography", false)
	blogSinglePostTitleBioColor = cIf(blogSinglePostTitleBioColorSetting.Isset("color"), blogSinglePostTitleBioColorSetting.Get("color"), S("#333333"))
	// Define css var.
	css = S("")
	// If blog archives Both Sidebars layout.
	if Same(S("both-sidebars"), entriesLayout) {
		// Both Sidebars layout blog archives content width.
		if !Empty(bsArchivesContentWidth) {
			css = cat(css, cat(S("@media only screen and (min-width: 960px){\n\t\t\t\t\t\tbody.blog.content-both-sidebars .content-area,\n\t\t\t\t\t\tbody.archive.content-both-sidebars .content-area {width: "), bsArchivesContentWidth, bsArchivesContentWidthUnit, S(";}\n\t\t\t\t\t\tbody.blog.content-both-sidebars.scs-style .widget-area.sidebar-secondary,\n\t\t\t\t\t\tbody.blog.content-both-sidebars.ssc-style .widget-area,\n\t\t\t\t\t\tbody.archive.content-both-sidebars.scs-style .widget-area.sidebar-secondary,\n\t\t\t\t\t\tbody.archive.content-both-sidebars.ssc-style .widget-area {left: -"), bsArchivesContentWidth, bsArchivesContentWidthUnit, S(";}\n\t\t\t\t\t}")))
		}
		// Both Sidebars layout blog archives sidebars width.
		if !Empty(bsArchivesSidebarsWidth) {
			css = cat(css, cat(S("@media only screen and (min-width: 960px){\n\t\t\t\t\t\tbody.blog.content-both-sidebars .widget-area,\n\t\t\t\t\t\tbody.archive.content-both-sidebars .widget-area{width:"), bsArchivesSidebarsWidth, bsArchivesSidebarsWidthUnit, S(";}\n\t\t\t\t\t\tbody.blog.content-both-sidebars.scs-style .content-area,\n\t\t\t\t\t\tbody.archive.content-both-sidebars.scs-style .content-area{left:"), bsArchivesSidebarsWidth, bsArchivesSidebarsWidthUnit, S(";}\n\t\t\t\t\t\tbody.blog.content-both-sidebars.ssc-style .content-area,\n\t\t\t\t\t\tbody.archive.content-both-sidebars.ssc-style .content-area{left:"), cMul(bsArchivesSidebarsWidth, I(2)), bsArchivesSidebarsWidthUnit, S(";}\n\t\t\t\t\t}")))
		}
	}
	// If single post Both Sidebars layout.
	if Same(S("both-sidebars"), singleLayout) {
		// Both Sidebars layout single post content width.
		if !Empty(bsSingleContentWidth) {
			css = cat(css, cat(S("@media only screen and (min-width: 960px){\n\t\t\t\t\t\tbody.single-post.content-both-sidebars .content-area {width: "), bsSingleContentWidth, bsSingleContentWidthUnit, S(";}\n\t\t\t\t\t\tbody.single-post.content-both-sidebars.scs-style .widget-area.sidebar-secondary,\n\t\t\t\t\t\tbody.single-post.content-both-sidebars.ssc-style .widget-area {left: -"), bsSingleContentWidth, bsSingleContentWidthUnit, S(";}\n\t\t\t\t\t}")))
		}
		// Both Sidebars layout blog archives sidebars width.
		if !Empty(bsSingleSidebarsWidth) {
			css = cat(css, cat(S("@media only screen and (min-width: 960px){\n\t\t\t\t\t\tbody.single-post.content-both-sidebars .widget-area{width:"), bsSingleSidebarsWidth, bsSingleSidebarsWidthUnit, S(";}\n\t\t\t\t\t\tbody.single-post.content-both-sidebars.scs-style .content-area{left:"), bsSingleSidebarsWidth, bsSingleSidebarsWidthUnit, S(";}\n\t\t\t\t\t\tbody.single-post.content-both-sidebars.ssc-style .content-area{left:"), cMul(bsSingleSidebarsWidth, I(2)), bsSingleSidebarsWidthUnit, S(";}\n\t\t\t\t\t}")))
		}
	}
	// Single post header background color.
	if !Empty(singlePostHeaderBgColor) && !Loose(S("#e5e5e5"), singlePostHeaderBgColor) {
		css = cat(css, cat(S(".single-post-header-wrap, .single-header-ocean-6 .blog-post-title, .single-header-ocean-7 .blog-post-title {background-color:"), singlePostHeaderBgColor, S(";}")))
	}
	// Single post header cover style overlay color.
	if !Empty(singlePostCoverOverlayClr) && !Loose(S("#000000b3"), singlePostCoverOverlayClr) {
		css = cat(css, cat(S(".single-post-header-wrap .header-color-overlay {background-color:"), singlePostCoverOverlayClr, S(";}")))
	}
	// Single post header meta icon color.
	if !Empty(singlePostMetaIconColor) && !Loose(S("#000"), singlePostMetaIconColor) {
		css = cat(css, cat(S(".ocean-single-post-header ul.meta-item li i  {color:"), singlePostMetaIconColor, S(";}")))
		css = cat(css, cat(S(".ocean-single-post-header ul.meta-item li .owp-icon use  {stroke:"), singlePostMetaIconColor, S(";}")))
	}
	// Blog thumbnail category color.
	if !Empty(thumbnailCategoryColor) && !Loose(S("#13aff0"), thumbnailCategoryColor) {
		css = cat(css, cat(S(".blog-entry.thumbnail-entry .blog-entry-category a{color:"), thumbnailCategoryColor, S(";}")))
	}
	// Blog thumbnail category hover color.
	if !Empty(thumbnailCategoryHoverColor) && !Loose(S("#333333"), thumbnailCategoryHoverColor) {
		css = cat(css, cat(S(".blog-entry.thumbnail-entry .blog-entry-category a:hover{color:"), thumbnailCategoryHoverColor, S(";}")))
	}
	// Blog thumbnail comments color.
	if !Empty(thumbnailCommentsColor) && !Loose(S("#ababab"), thumbnailCommentsColor) {
		css = cat(css, cat(S(".blog-entry.thumbnail-entry .blog-entry-comments, .blog-entry.thumbnail-entry .blog-entry-comments a{color:"), thumbnailCommentsColor, S(";}")))
	}
	// Blog thumbnail comments hover color.
	if !Empty(thumbnailCommentsHoverColor) && !Loose(S("#13aff0"), thumbnailCommentsHoverColor) {
		css = cat(css, cat(S(".blog-entry.thumbnail-entry .blog-entry-comments a:hover{color:"), thumbnailCommentsHoverColor, S(";}")))
	}
	// Blog thumbnail date color.
	if !Empty(thumbnailDateColor) && !Loose(S("#ababab"), thumbnailDateColor) {
		css = cat(css, cat(S(".blog-entry.thumbnail-entry .blog-entry-date{color:"), thumbnailDateColor, S(";}")))
	}
	// Blog infinite scroll spinners color.
	if !Empty(infiniteScrollSpinnersColor) && !Loose(S("#333333"), infiniteScrollSpinnersColor) {
		css = cat(css, cat(S(".loader-ellips__dot{background-color:"), infiniteScrollSpinnersColor, S(";}")))
	}
	// Blog load more pagination color.
	if !Empty(loadMoreBtnColor) && !Loose(S(""), loadMoreBtnColor) {
		css = cat(css, cat(S(".load-more-pagination.load-more-post .button{background-color:"), loadMoreBtnColor, S(";}")))
	}
	if !Empty(loadMoreBtnColorHover) && !Loose(S(""), loadMoreBtnColorHover) {
		css = cat(css, cat(S(".load-more-pagination.load-more-post .button:hover{background-color:"), loadMoreBtnColorHover, S(";}")))
	}
	if !Empty(loadMoreBtnTextColor) && !Loose(S(""), loadMoreBtnTextColor) {
		css = cat(css, cat(S(".load-more-pagination.load-more-post .button{color:"), loadMoreBtnTextColor, S(";}")))
	}
	if !Empty(loadMoreBtnTextColorHover) && !Loose(S(""), loadMoreBtnTextColorHover) {
		css = cat(css, cat(S(".load-more-pagination.load-more-post .button:hover{color:"), loadMoreBtnTextColorHover, S(";}")))
	}
	// Title/breadcrumb position.
	if !Empty(titleBreadcrumbPosition) && !Loose(S("center"), titleBreadcrumbPosition) {
		css = cat(css, cat(S(".single-post .background-image-page-header .page-header-inner, .single-post .background-image-page-header .site-breadcrumbs{text-align:"), titleBreadcrumbPosition, S(";}")))
	}
	if !Empty(blogImageOverlayClr) && !Loose(S("rgba(0,0,0,.2)"), blogImageOverlayClr) {
		css = cat(css, cat(S(".blog-entry.post .thumbnail .overlay{background-color:"), blogImageOverlayClr, S(";}")))
	}
	if !Empty(blogTitleColor) && !Loose(S("#333333"), blogTitleColor) {
		css = cat(css, cat(S(".blog-entry.post .blog-entry-header .entry-title a{color:"), blogTitleColor, S(";}")))
	}
	if !Empty(blogTitleColorHover) && !Loose(S(""), blogTitleColorHover) {
		css = cat(css, cat(S(".blog-entry.post .blog-entry-header .entry-title a:hover{color:"), blogTitleColorHover, S(";}")))
	}
	if !Empty(blogArchiveMetaColor) && !Loose(S(""), blogArchiveMetaColor) {
		css = cat(css, cat(S(".blog-entry ul.meta li, .blog-entry ul.meta li a{color:"), blogArchiveMetaColor, S(";}")))
	}
	if !Empty(blogArchiveMetaHoverColor) && !Loose(S(""), blogArchiveMetaHoverColor) {
		css = cat(css, cat(S(".blog-entry ul.meta li a:hover{color:"), blogArchiveMetaHoverColor, S(";}")))
	}
	if !Empty(blogArchiveMetaIconColor) && !Loose(S(""), blogArchiveMetaIconColor) {
		css = cat(css, cat(S(".blog-entry ul.meta li i{color:"), blogArchiveMetaIconColor, S(";}")))
		css = cat(css, cat(S(".blog-entry ul.meta li .owp-icon use{stroke:"), blogArchiveMetaIconColor, S(";}")))
	}
	if !Empty(blogArchiveContentColor) && !Loose(S(""), blogArchiveContentColor) {
		css = cat(css, cat(S(".blog-entry.post .blog-entry-summary{color:"), blogArchiveContentColor, S(";}")))
	}
	if !Empty(blogArchiveReadmoreColor) && !Loose(S(""), blogArchiveReadmoreColor) {
		css = cat(css, cat(S(".blog-entry.post .blog-entry-readmore a{color:"), blogArchiveReadmoreColor, S(";}")))
	}
	if !Empty(blogArchiveReadmoreHoverColor) && !Loose(S(""), blogArchiveReadmoreHoverColor) {
		css = cat(css, cat(S(".blog-entry.post .blog-entry-readmore a:hover{color:"), blogArchiveReadmoreHoverColor, S(";}")))
	}
	// Single post meta icons color.
	if !Empty(themePostIconsColor) && !Loose(S("#333333"), themePostIconsColor) {
		css = cat(css, cat(S(".single-post ul.meta li i{color:"), themePostIconsColor, S(";}")))
		css = cat(css, cat(S(".single-post ul.meta li .owp-icon use{stroke:"), themePostIconsColor, S(";}")))
	}
	if !Empty(blogPostTitleColor) && !Loose(S("#333333"), blogPostTitleColor) {
		css = cat(css, cat(S(".single-post .entry-title{color:"), blogPostTitleColor, S(";}")))
	}
	if !Empty(blogPostMetaColor) && !Loose(S("#333333"), blogPostMetaColor) {
		css = cat(css, cat(S(".single-post ul.meta li, .single-post ul.meta li a{color:"), blogPostMetaColor, S(";}")))
	}
	if !Empty(blogPostMetaColorHover) && !Loose(S(""), blogPostMetaColorHover) {
		css = cat(css, cat(S(".single-post ul.meta li a:hover{color:"), blogPostMetaColorHover, S(";}")))
	}
	if !Empty(blogSingleContentLinkColor) && !Loose(S(""), blogSingleContentLinkColor) {
		css = cat(css, cat(S(".single-post .entry-content a{color:"), blogSingleContentLinkColor, S(";}")))
	}
	if !Empty(blogSingleContentLinkColorHover) && !Loose(S(""), blogSingleContentLinkColorHover) {
		css = cat(css, cat(S(".single-post .entry-content a:hover{color:"), blogSingleContentLinkColorHover, S(";}")))
	}
	if !Empty(blogSingleRelatedPostTitleColor) && !Loose(S(""), blogSingleRelatedPostTitleColor) {
		css = cat(css, cat(S(".single-post .related-post-title a{color:"), blogSingleRelatedPostTitleColor, S(";}")))
	}
	if !Empty(blogSingleRelatedPostTitleColorHover) && !Loose(S(""), blogSingleRelatedPostTitleColorHover) {
		css = cat(css, cat(S(".single-post .related-post-title a:hover{color:"), blogSingleRelatedPostTitleColorHover, S(";}")))
	}
	if !Empty(blogSingleRelatedPostDateColor) && !Loose(S(""), blogSingleRelatedPostDateColor) {
		css = cat(css, cat(S(".single-post #related-posts time.published{color:"), blogSingleRelatedPostDateColor, S(";}")))
		css = cat(css, cat(S(".single-post #related-posts time.published .owp-icon use{stroke:"), blogSingleRelatedPostDateColor, S(";}")))
	}
	// Single content width.
	if !Empty(singleContentWidth) && !Loose(S("700"), singleContentWidth) {
		css = cat(css, cat(S("\n\t\t\t\t.single-post.content-max-width #wrap .thumbnail,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-buttons,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-verse,\n\t\t\t\t.single-post.content-max-width #wrap .entry-header,\n\t\t\t\t.single-post.content-max-width #wrap ul.meta,\n\t\t\t\t.single-post.content-max-width #wrap .entry-content p,\n\t\t\t\t.single-post.content-max-width #wrap .entry-content h1,\n\t\t\t\t.single-post.content-max-width #wrap .entry-content h2,\n\t\t\t\t.single-post.content-max-width #wrap .entry-content h3,\n\t\t\t\t.single-post.content-max-width #wrap .entry-content h4,\n\t\t\t\t.single-post.content-max-width #wrap .entry-content h5,\n\t\t\t\t.single-post.content-max-width #wrap .entry-content h6,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-image,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-gallery,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-video,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-quote,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-text-columns,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-code,\n\t\t\t\t.single-post.content-max-width #wrap .entry-content ul,\n\t\t\t\t.single-post.content-max-width #wrap .entry-content ol,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-cover-text,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-cover,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-columns,\n\t\t\t\t.single-post.content-max-width #wrap .post-tags,\n\t\t\t\t.single-post.content-max-width #wrap .comments-area,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-embed,\n\t\t\t\t#wrap .wp-block-separator.is-style-wide:not(.size-full){max-width:"), singleContentWidth, S("px;}\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-image.alignleft,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-image.alignright{max-width:"), cDiv(singleContentWidth, I(2)), S("px;}\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-image.alignleft{margin-left: calc( 50% - "), cDiv(singleContentWidth, I(2)), S("px);}\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-image.alignright{margin-right: calc( 50% - "), cDiv(singleContentWidth, I(2)), S("px);}\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-embed,\n\t\t\t\t.single-post.content-max-width #wrap .wp-block-verse {margin-left: auto; margin-right: auto;}\n\t\t\t")))
	}
	if !Empty(singleTitleBgImageTitle) && !Loose(S(""), singleTitleBgImageTitle) {
		css = cat(css, cat(S(".single .page-header.background-image-page-header .page-header-title{color:"), singleTitleBgImageTitle, S(";}")))
	}
	if !Empty(singleTitleBgImageBreadcrumb) && !Loose(S(""), singleTitleBgImageBreadcrumb) {
		css = cat(css, cat(S(".single .background-image-page-header .site-breadcrumbs, .single .background-image-page-header .site-breadcrumbs a{color:"), singleTitleBgImageBreadcrumb, S(";}")))
	}
	if !Empty(singleTitleBgImageSep) && !Loose(S(""), singleTitleBgImageSep) {
		css = cat(css, cat(S(".single .site-breadcrumbs ul li .breadcrumb-sep, .single .site-breadcrumbs ol li .breadcrumb-sep{color:"), singleTitleBgImageSep, S(";}")))
	}
	if !Empty(blogSinglePostTitleColor) && !Loose(S("#333333"), blogSinglePostTitleColor) {
		css = cat(css, cat(S(".ocean-single-post-header .single-post-title{color:"), blogSinglePostTitleColor, S(";}")))
	}
	if !Empty(blogSinglePostTitleMetaColor) && !Loose(S("#333333"), blogSinglePostTitleMetaColor) {
		css = cat(css, cat(S(".ocean-single-post-header ul.meta-item li, .ocean-single-post-header ul.meta-item li a{color:"), blogSinglePostTitleMetaColor, S(";}")))
	}
	if !Empty(blogSinglePostTitleMetaColorHvr) && !Loose(S(""), blogSinglePostTitleMetaColorHvr) {
		css = cat(css, cat(S(".ocean-single-post-header ul.meta-item li a:hover{color:"), blogSinglePostTitleMetaColorHvr, S(";}")))
	}
	if !Empty(blogSinglePostTitleAuthorColor) && !Loose(S("#333333"), blogSinglePostTitleAuthorColor) {
		css = cat(css, cat(S(".ocean-single-post-header .post-author-name, .ocean-single-post-header .post-author-name a{color:"), blogSinglePostTitleAuthorColor, S(";}")))
	}
	if !Empty(blogSinglePostTitleBioColor) && !Loose(S("#333333"), blogSinglePostTitleBioColor) {
		css = cat(css, cat(S(".ocean-single-post-header .post-author-description{color:"), blogSinglePostTitleBioColor, S(";}")))
	}
	// Return CSS.
	if !Empty(css) {
		output = cat(output, cat(S("/* Blog CSS */"), css))
	}
	// Return output css.
	return output
}
