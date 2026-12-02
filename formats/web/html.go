package web

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/jphastings/dotpostcard/formats"
	"github.com/jphastings/dotpostcard/types"
)

//go:generate qtc -file postcard.html.qtpl

type htmlVars struct {
	types.Metadata
	ImageExt string
}

func createHTML(pc types.Postcard, format string) formats.FileWriter {
	v := htmlVars{
		Metadata: pc.Meta,
		ImageExt: "." + format,
	}
	v.Metadata.Name = pc.Name

	writer := func(w io.Writer) error {
		WriteHTML(w, v)
		return nil
	}

	return formats.NewFileWriter(fmt.Sprintf("%s.html", pc.Name), "text/html", writer)
}

// sideAlt describes a side as its description followed by its transcription, or the fallback if it has neither.
func sideAlt(side types.Side, fallback string) string {
	// Collapsing whitespace stops a multi-paragraph transcription putting a "\n\n" in the fragment,
	// which must only separate its two sections.
	description := strings.Join(strings.Fields(side.Description), " ")
	transcription := strings.Join(strings.Fields(side.Transcription.Text), " ")

	switch {
	case description == "" && transcription == "":
		return fallback
	case description == "" || transcription == "":
		return description + transcription
	}

	if last, _ := utf8.DecodeLastRuneInString(description); strings.ContainsRune(".!?…", last) {
		return description + " " + transcription
	}
	return description + ". " + transcription
}
