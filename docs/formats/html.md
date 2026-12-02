# HTML

Used in conjunction with the [css](css.md) and [web](web.md) formats, this output format creates a sample `{name}.html` file with an HTML fragment that's suitable to display the postcard being converted.

> [!TIP]
> The HTML fragment produced has two sections separated by `\n\n` (the only `\n\n` in the file). The first of these sections can be discarded if you're injecting the HTML into an already established postcards page.

> [!NOTE]
> In the unlikely even that the CSS being produced by the [css](css.md) format changes in a backwards incompatible way (which will only happen after a breaking change release of this tool) then any HTML previously produced by this format may also need to be updated. Details on how to manually make the needed changes will be in the release notes for this tool.

## Accessibility

A postcard that turns over has a checkbox, labelled "Turn the postcard over". Keyboard users reach it with <kbd>Tab</kbd> and turn the card with <kbd>Space</kbd>, and the [css](css.md) outlines the card while it has focus.

Each side's description and transcription are read out as that side's image: the front's are the `<img>`'s alt text, and the back's label a `role="img"` element. Screen readers only get the side that's showing, so turning the card over changes what they read. A one-sided postcard is a plain `<div>`, with no checkbox.

## Upgrading older HTML

HTML from earlier versions of this tool keeps working unchanged. Its cards still turn over, but they can't be turned with the keyboard, and only the front is described.

To upgrade, make the postcard's HTML again, or edit it by hand. A postcard that turns over now looks like this:

```html
<input type="checkbox" id="postcard-pyramids" aria-label="Turn the postcard over" aria-describedby="postcard-pyramids-card">
<label for="postcard-pyramids" id="postcard-pyramids-card" class="postcard flip-book landscape" style="…">
	<img class="front" src="pyramids.postcard.webp" loading="lazy" alt="…">
	<span class="back" role="img" aria-label="…"></span>
	<div class="shadow"></div>
</label>
```

The changes are:

- Remove `style="display:none"` from the `<input>`, and add its two `aria-` attributes.
- Add the `id` to the `<label>`.
- Add `class="front"` to the `<img>`, and add a `<span class="back" role="img">` after it, with the back's description as its `aria-label`.

HTML from this version needs the `postcards.css` from this version or later. With an older stylesheet the checkbox would be visible.

## Example

The following three output formats will create an HTML file that makes use of the CSS & web files to show the postcard in a visually appealing way.

```sh
$ postcards -f html,css,web pyramids-front.jpg
⚙︎ Converting 1 postcard into 3 different formats…
pyramids-front.jpg (Component files) → (HTML) pyramids.html
pyramids-front.jpg (Component files) → (CSS) postcards.css
pyramids-front.jpg (Component files) → (Web) pyramids.postcard.jpg
```
