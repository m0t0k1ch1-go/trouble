package trouble

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type report struct {
	msg      string
	details  []reportDetail
	branches []report
}

func newReport(err error, outerFrames []string) report {
	r := report{
		msg: err.Error(),
	}

	for ; err != nil; err = errors.Unwrap(err) {
		switch err := err.(type) {

		case *structuredError:
			rd := newReportDetail(err, outerFrames)
			r.details = append(r.details, rd)
			outerFrames = rd.frames

		case interface{ Unwrap() []error }:
			for _, err := range err.Unwrap() {
				if err == nil {
					continue
				}

				r.branches = append(r.branches, newReport(err, outerFrames))
			}
		}
	}

	return r
}

func (r report) body() string {
	sections := []string{}

	for _, rd := range r.details {
		sections = append(sections, rd.title+"\n"+indentLines(rd.body()))
	}

	if len(r.branches) > 0 {
		branchStrs := []string{}

		for idx, branch := range r.branches {
			branchStr := fmt.Sprintf("[%d] %s", idx, strings.ReplaceAll(branch.msg, "\n", "\n    "))
			if body := branch.body(); len(body) > 0 {
				branchStr += "\n" + indentLines(body)
			}

			branchStrs = append(branchStrs, branchStr)
		}

		sections = append(sections, "branches:\n"+indentLines(strings.Join(branchStrs, "\n")))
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

func (rd reportDetail) stackTrace() string {
	lines := rd.frames[:len(rd.frames)-rd.commonFrameCount]
	if rd.commonFrameCount > 0 {
		lines = slices.Concat(lines, []string{fmt.Sprintf("... %d more", rd.commonFrameCount)})
	}

	return strings.Join(lines, "\n")
}

func (rd reportDetail) body() string {
	sections := []string{}

	if len(rd.attrs) > 0 {
		attrStrs := []string{}

		for _, attr := range rd.attrs {
			attrStrs = append(attrStrs, fmt.Sprintf("%s: %v", attr.key, attr.value))
		}

		sections = append(sections, "attributes:\n"+indentLines(strings.Join(attrStrs, "\n")))
	}

	sections = append(sections, "stacktrace:\n"+indentLines(rd.stackTrace()))

	return strings.Join(sections, "\n")
}

func indentLines(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}
