package web

import (
	"html"
	"strings"
	"testing"

	"github.com/jphastings/dotpostcard/internal/testhelpers"
	"github.com/jphastings/dotpostcard/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func htmlFor(t *testing.T, pc types.Postcard) string {
	data, err := createHTML(pc, "webp").Bytes()
	require.NoError(t, err)
	return string(data)
}

func altAttr(text string) string {
	return `alt="` + html.EscapeString(text) + `"`
}

func labelAttr(text string) string {
	return `aria-label="` + html.EscapeString(text) + `"`
}

func tagStartingWith(t *testing.T, markup, prefix string) string {
	start := strings.Index(markup, prefix)
	if !assert.GreaterOrEqual(t, start, 0, "no %s in the HTML", prefix) {
		return ""
	}
	return markup[start : start+strings.Index(markup[start:], ">")]
}

func TestFlippingPostcardsAreKeyboardAndScreenReaderAccessible(t *testing.T) {
	for _, flip := range types.ValidFlips {
		if flip == types.FlipNone {
			continue
		}

		t.Run(string(flip), func(t *testing.T) {
			pc := testhelpers.SamplePostcard
			pc.Meta.Flip = flip
			markup := htmlFor(t, pc)

			checkbox := tagStartingWith(t, markup, "<input")
			assert.Contains(t, checkbox, `type="checkbox"`)
			assert.Contains(t, checkbox, `aria-label="Turn the postcard over"`)
			assert.NotContains(t, checkbox, "display:none")
			assert.NotContains(t, checkbox, "hidden")

			assert.Contains(t, tagStartingWith(t, markup, `<img class="front"`), altAttr("The word 'Front' in large blue letters. Front"))
			back := tagStartingWith(t, markup, `<span class="back"`)
			assert.Contains(t, back, `role="img"`)
			assert.Contains(t, back, labelAttr("The word 'Back' in large red letters. Back"))
			assert.Equal(t, 1, strings.Count(markup, "<img"))
		})
	}
}

func TestOneSidedPostcardHasNoCheckbox(t *testing.T) {
	pc := testhelpers.SamplePostcard
	pc.Meta.Flip = types.FlipNone
	markup := htmlFor(t, pc)

	assert.NotContains(t, markup, "<input")
	assert.Contains(t, tagStartingWith(t, markup, "<img"), altAttr("The word 'Front' in large blue letters. Front"))
}

func TestMultiParagraphTranscriptionKeepsHTMLSectionsSeparate(t *testing.T) {
	pc := testhelpers.SamplePostcard
	pc.Meta.Back.Transcription.Text = "Dear Bob,\n\nWish you were here"

	assert.Equal(t, 1, strings.Count(htmlFor(t, pc), "\n\n"))
}

func TestUndescribedPostcardsHaveFallbackAlts(t *testing.T) {
	pc := testhelpers.SamplePostcard
	pc.Meta.Front = types.Side{}
	pc.Meta.Back = types.Side{}

	markup := htmlFor(t, pc)
	assert.Contains(t, markup, altAttr("The front of a postcard"))
	assert.Contains(t, markup, labelAttr("The back of a postcard"))

	pc.Meta.Flip = types.FlipNone
	assert.Contains(t, htmlFor(t, pc), altAttr("A postcard"))
}

func TestSideAlt(t *testing.T) {
	side := func(description, transcription string) types.Side {
		return types.Side{Description: description, Transcription: types.AnnotatedText{Text: transcription}}
	}

	tests := map[string]struct {
		side types.Side
		want string
	}{
		"description only":                   {side("A beach", ""), "A beach"},
		"transcription only":                 {side("", "Wish you were here"), "Wish you were here"},
		"description without punctuation":    {side("A beach", "Wish you were here"), "A beach. Wish you were here"},
		"description ending in a full stop":  {side("A beach.", "Wish you were here"), "A beach. Wish you were here"},
		"description ending in an ellipsis":  {side("A beach…", "Wish you were here"), "A beach… Wish you were here"},
		"paragraph breaks become spaces":     {side("A beach", "Dear Bob,\n\nWish you were here"), "A beach. Dear Bob, Wish you were here"},
		"whitespace alone counts as nothing": {side(" ", "\n"), "fallback"},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, sideAlt(tt.side, "fallback"))
		})
	}
}
