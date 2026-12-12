package exams

import (
	"bytes"
	"fmt"

	"github.com/ledongthuc/pdf"
)

// minPictureWidth is how wide (in pixels) an image must be to count as a
// pasted table rather than a logo or a stamp.
const minPictureWidth = 600

// PicturePages returns the numbers (from 1) of the pages that hold a large
// picture but no course codes as text. On those pages the exam table was
// pasted as an image, so the parser can't read it: the University of Hail
// schedules put the general preparation courses (AINT115, EDUC125 and so on)
// on such a page.
func PicturePages(data []byte) (pages []int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("reading pages: %v", r)
		}
	}()

	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}

	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() || !hasLargeImage(p.Resources(), 0) {
			continue
		}
		text, err := p.GetPlainText(nil)
		if err != nil {
			continue
		}
		if len(courseCodeRegex.FindAllString(text, 1)) == 0 {
			pages = append(pages, i)
		}
	}
	return pages, nil
}

// hasLargeImage looks through a page's (or form's) XObjects for an image at
// least minPictureWidth wide, going into nested forms a couple of levels deep.
func hasLargeImage(resources pdf.Value, depth int) bool {
	xobjects := resources.Key("XObject")
	for _, name := range xobjects.Keys() {
		x := xobjects.Key(name)
		switch x.Key("Subtype").Name() {
		case "Image":
			if x.Key("Width").Int64() >= minPictureWidth {
				return true
			}
		case "Form":
			if depth < 2 && hasLargeImage(x.Key("Resources"), depth+1) {
				return true
			}
		}
	}
	return false
}
