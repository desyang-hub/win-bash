package progress

import (
	"io"

	"github.com/cheggaaa/pb/v3"
)

// NewProgressBar creates a new progress bar with the given total.
// Pass -1 for total if unknown.
func NewProgressBar(total int, writer ...io.Writer) *pb.ProgressBar {
	w := io.Writer(nil)
	if len(writer) > 0 {
		w = writer[0]
	}
	tmpl := `{{ counters . }} {{ bar . "[" "=" "-" ">" "]" }} {{ percentage . }} {{ speed . }}`
	bar := pb.New(total).SetTemplate(pb.Simple)
	bar.SetTemplateString(tmpl)
	if w != nil {
		bar.SetWriter(w)
	}
	bar.Start()
	return bar
}
