package trouble

import (
	"errors"
	"fmt"
	"strings"
)

type report struct {
	msg      string
	details  []reportDetail
	branches []report
}

func newReport(err error) report {
	r := report{
		msg: err.Error(),
	}

	for ; err != nil; err = errors.Unwrap(err) {
		switch err := err.(type) {

		case *structuredError:
			r.details = append(r.details, newReportDetail(err))

		case interface{ Unwrap() []error }:
			for _, wrappedErr := range err.Unwrap() {
				if wrappedErr == nil {
					continue
				}

				r.branches = append(r.branches, newReport(wrappedErr))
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
	title  string
	attrs  []attribute
	frames []string
}

func newReportDetail(structuredErr *structuredError) reportDetail {
	return reportDetail{
		title:  structuredErr.title(),
		attrs:  structuredErr.attrs,
		frames: structuredErr.frames(),
	}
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

	sections = append(sections, "stacktrace:\n"+indentLines(strings.Join(rd.frames, "\n")))

	return strings.Join(sections, "\n")
}

func indentLines(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}
