package contentvalidation

import "strings"

// Image is the format-neutral description of an image record.
type Image struct {
	Name     string // display name: "name.ext" (WPD) or "N.type" (TRB)
	Format   string // DXT1/DXT3/DXT5/X8R8G8B8/A8R8G8B8...
	Width    uint32
	Height   uint32
	MipCount uint32 // per face
	Cubemap  bool
}

// ImageReport compares one candidate record with the target record.
type ImageReport struct {
	Name                         string
	Found                        bool
	FormatExpected, FormatActual string
	FormatOK                     bool
	WidthExpected, HeightExpected uint32
	WidthActual, HeightActual     uint32
	DimsOK                        bool
	MipsExpected, MipsActual      uint32
	MipsOK, CubeOK                bool
	Compatible                    bool
}

// ImageSetReport compares a candidate image set with the target set.
type ImageSetReport struct {
	Records            []ImageReport
	MissingNames       []string // candidate names absent from the target (error)
	MissingTargetNames []string // target names absent from the candidate (warning)
	Compatible         bool
}

// CompareImages compares candidate image records against target records by
// name. Missing candidate names make the set incompatible; target names absent
// from the candidate are reported for a warning.
func CompareImages(target, candidate []Image) ImageSetReport {
	targetByName := make(map[string]Image, len(target))
	targetOrder := make([]string, 0, len(target))
	for _, img := range target {
		key := imageNameKey(img.Name)
		if key == "" {
			continue
		}
		if _, exists := targetByName[key]; exists {
			continue
		}
		targetByName[key] = img
		targetOrder = append(targetOrder, key)
	}

	out := ImageSetReport{
		Records:      make([]ImageReport, 0, len(candidate)),
		Compatible:   len(candidate) > 0,
		MissingNames: []string{},
	}
	consumed := make(map[string]bool, len(candidate))
	for _, img := range candidate {
		key := imageNameKey(img.Name)
		rep := ImageReport{Name: img.Name}
		if key == "" {
			rep.Compatible = false
			out.MissingNames = append(out.MissingNames, img.Name)
			out.Records = append(out.Records, rep)
			continue
		}
		targetImg, ok := targetByName[key]
		if !ok {
			rep.Compatible = false
			out.MissingNames = append(out.MissingNames, img.Name)
			out.Records = append(out.Records, rep)
			continue
		}
		consumed[key] = true
		rep.Found = true
		rep.FormatExpected = targetImg.Format
		rep.FormatActual = img.Format
		rep.FormatOK = strings.EqualFold(strings.TrimSpace(targetImg.Format), strings.TrimSpace(img.Format))
		rep.WidthExpected = targetImg.Width
		rep.HeightExpected = targetImg.Height
		rep.WidthActual = img.Width
		rep.HeightActual = img.Height
		rep.DimsOK = targetImg.Width == img.Width && targetImg.Height == img.Height
		rep.MipsExpected = targetImg.MipCount
		rep.MipsActual = img.MipCount
		rep.MipsOK = targetImg.MipCount == img.MipCount
		rep.CubeOK = targetImg.Cubemap == img.Cubemap
		rep.Compatible = rep.FormatOK && rep.DimsOK && rep.MipsOK && rep.CubeOK
		out.Records = append(out.Records, rep)
	}

	for _, key := range targetOrder {
		if !consumed[key] {
			out.MissingTargetNames = append(out.MissingTargetNames, targetByName[key].Name)
		}
	}
	for _, rep := range out.Records {
		if !rep.Compatible {
			out.Compatible = false
			break
		}
	}
	return out
}

func imageNameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// PayloadReport compares the candidate image payload size with the expected
// layout size (target payload, or the maximum table extent when the target
// payload is unavailable).
type PayloadReport struct {
	Expected   int64
	Actual     int64
	Compatible bool
}

// ComparePayload reports whether the candidate payload matches the expected
// layout size.
func ComparePayload(expected, actual int64) PayloadReport {
	return PayloadReport{
		Expected:   expected,
		Actual:     actual,
		Compatible: expected == actual,
	}
}
