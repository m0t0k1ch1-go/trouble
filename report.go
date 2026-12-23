package trouble

import (
	"errors"
	"fmt"
	"strings"
)

type report struct {
	Message  string         `json:"message"`
	Details  []reportDetail `json:"details,omitempty"`
	Branches []report       `json:"branches,omitempty"`
}

func newReport(err error) report {
	r := report{
		Message: err.Error(),
	}

	for ; err != nil; err = errors.Unwrap(err) {
		switch err := err.(type) {

		case *structuredError:
			r.Details = append(r.Details, newReportDetail(err))

		case interface{ Unwrap() []error }:
			for _, wrappedErr := range err.Unwrap() {
				if wrappedErr == nil {
					continue
				}

				r.Branches = append(r.Branches, newReport(wrappedErr))
			}
		}
	}

	return r
}

func (r report) body() string {
	sections := []string{}

	for _, rd := range r.Details {
		sections = append(sections, rd.Title+"\n"+indentLines(rd.body()))
	}

	if len(r.Branches) > 0 {
		branchStrs := []string{}

		for idx, branch := range r.Branches {
			branchStr := fmt.Sprintf("[%d] %s", idx, strings.ReplaceAll(branch.Message, "\n", "\n    "))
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
	Title      string      `json:"title"`
	Attributes []attribute `json:"attributes,omitempty"`
	StackTrace string      `json:"stacktrace"`
}

func newReportDetail(structuredErr *structuredError) reportDetail {
	return reportDetail{
		Title:      structuredErr.title(),
		Attributes: structuredErr.attrs,
		StackTrace: strings.Join(structuredErr.frames(), "\n"),
	}
}

func (rd reportDetail) body() string {
	sections := []string{}

	if len(rd.Attributes) > 0 {
		attrStrs := []string{}

		for _, attr := range rd.Attributes {
			attrStrs = append(attrStrs, attr.String())
		}

		sections = append(sections, "attributes:\n"+indentLines(strings.Join(attrStrs, "\n")))
	}

	sections = append(sections, "stacktrace:\n"+indentLines(rd.StackTrace))

	return strings.Join(sections, "\n")
}

func indentLines(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}
