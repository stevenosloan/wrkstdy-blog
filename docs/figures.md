# Figures

A paragraph that starts with an image becomes a `<figure>`. Text on the lines right under the image, with no blank line between, becomes its `<figcaption>`.

```markdown
![Rowboat tied to the dock](dock.jpg)
First morning: fog didn't lift until *ten*.
```

The caption is normal inline markdown, so it can have links and emphasis. Leave it off for a figure with no caption.

The alt text and the caption do different jobs: alt text describes the photo for someone who can't see it, and the caption is what I'd say about it. See `voice/photo-captions.md`.

## Photos in a page bundle

A relative path, like `dock.jpg`, points at a photo in the post's folder. Those are resized to 640, 960, and 1280px wide, encoded as AVIF, WebP, and a JPEG fallback, and served in a `<picture>` with `srcset`, `sizes="auto"`, and `loading="lazy"`. The readme's "Journal entries and photos" section covers the pipeline, and how to import photos with `go tool mage photos`.

A landscape photo (wider than it's tall) spans `--wide`, wider than the text column, as `<figure class="wide">`, with its caption still lined up with the text. Square and portrait photos stay in the column.

A photo under 1280px wide gets fewer sizes, and the build prints a warning, since it'll look soft on high-res screens. It still builds.

Absolute paths (`/static/x.png`) and URLs are left as they are, with no resizing.

## Loading a photo straight away

Photos load lazily. For one near the top of the page, add an attribute block right after the image:

```markdown
![A friend on the trail](trail.jpg){loading=eager}
Out on the trail, where these got talked about.
```

`loading=eager` and `loading=lazy` are the only attributes. Anything else in the braces, or a missing `}`, stops the build, so a typo doesn't go unnoticed.

## Mosaics

Two or more images, one per line with no blank lines between, become a mosaic: one `<figure class="mosaic">` with the photos in justified rows. Each row shares a height and every photo keeps its shape, so nothing is cropped. It spans `--wide` (up to `--measure-wide`, 50rem), wider than the text column, while its caption stays lined up with the text. Lines after the last image caption the whole set:

```markdown
![Longleaf pines over the road](pines.jpg)
![Saw palmetto in the shade](palmetto.jpg)
![A burnt stump](stump.jpg)
The pine savanna, on the drive out.
```

Each photo links to its largest size. On pages with a mosaic, `assets/js/lightbox.js` loads and opens those links in a full-screen viewer instead; the arrow keys (or the buttons) step through the rest of the mosaic, and Esc or a click outside the photo closes it. Without JS, and in the RSS feed, the links still open the photo.

A blank line between images makes separate figures again, and text on an image's own line keeps the paragraph as it is. Attribute blocks like `{loading=eager}` still work on each image.

Code: `internal/site/mosaic.go`. Styles: `.mosaic` and `.lightbox` in `assets/css/pages/post.css`.

## Errors

The build stops when an image:

- points outside the post's folder (`../other-post/photo.jpg`),
- can't be read or decoded,
- has a color profile other than sRGB or Display P3.

Code: `internal/site/figure.go`, with resizing in `internal/site/images.go`.
