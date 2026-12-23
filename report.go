package trouble

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type report struct {
	msg     string
	details []reportDetail
	errs    []report
}

func newReport(err error, outerFrames []string) report {
	r := report{
		msg: err.Error(),
	}

	for ; err != nil; err = errors.Unwrap(err) {
		switch err := err.(type) {
		case *structuredError:
			d := newReportDetail(err, outerFrames)
			r.details = append(r.details, d)
			outerFrames = d.frames
		case interface{ Unwrap() []error }:
			for _, err := range err.Unwrap() {
				if err == nil {
					continue
				}

				r.errs = append(r.errs, newReport(err, outerFrames))
			}
		}
	}

	return r
}

func (r report) body() string {
	sections := []string{}
	for _, d := range r.details {
		sections = append(sections, d.text())
	}

	if len(r.errs) > 0 {
		items := []string{}
		for i, errReport := range r.errs {
			item := fmt.Sprintf("[%d] %s", i, strings.ReplaceAll(errReport.msg, "\n", "\n    "))
			if body := errReport.body(); len(body) > 0 {
				item += "\n" + indentLines(body)
			}

			items = append(items, item)
		}

		section := "errors:\n" + indentLines(strings.Join(items, "\n"))
		if len(sections) == 0 {
			return section
		}

		sections[len(sections)-1] += "\n" + indentLines(section)
	}

	return strings.Join(sections, "\n")
}

type reportDetail struct {
	title            string
	attrs            []attribute
	frames           []string
	commonFrameCount int
}

func newReportDetail(structuredErr *structuredError, outerFrames []string) reportDetail {
	frames := structuredErr.frames()

	n := 0
	for n < min(len(frames), len(outerFrames)) && frames[len(frames)-1-n] == outerFrames[len(outerFrames)-1-n] {
		n++
	}

	return reportDetail{
		title:            structuredErr.title(),
		attrs:            structuredErr.attrs,
		frames:           frames,
		commonFrameCount: n,
	}
}

func (d reportDetail) stackTrace() string {
	lines := d.frames[:len(d.frames)-d.commonFrameCount]
	if d.commonFrameCount > 0 {
		lines = slices.Concat(lines, []string{fmt.Sprintf("... %d more", d.commonFrameCount)})
	}

	return strings.Join(lines, "\n")
}

func (d reportDetail) text() string {
	sections := []string{}
	if len(d.attrs) > 0 {
		lines := []string{}
		for _, attr := range d.attrs {
			lines = append(lines, fmt.Sprintf("%s: %v", attr.key, attr.value))
		}

		sections = append(sections, "attributes:\n"+indentLines(strings.Join(lines, "\n")))
	}
	sections = append(sections, "stacktrace:\n"+indentLines(d.stackTrace()))

	return d.title + "\n" + indentLines(strings.Join(sections, "\n"))
}

func indentLines(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}
