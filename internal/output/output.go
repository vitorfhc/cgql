package output

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"
)

func JSON(v interface{}) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("encoding JSON output: %w", err)
	}
	return nil
}

type TablePrinter struct {
	w *tabwriter.Writer
}

func NewTable() *TablePrinter {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	return &TablePrinter{w: w}
}

func (t *TablePrinter) Header(cols ...string) {
	for i, col := range cols {
		if i > 0 {
			fmt.Fprint(t.w, "\t")
		}
		fmt.Fprint(t.w, col)
	}
	fmt.Fprintln(t.w)
}

func (t *TablePrinter) Row(vals ...string) {
	for i, val := range vals {
		if i > 0 {
			fmt.Fprint(t.w, "\t")
		}
		fmt.Fprint(t.w, val)
	}
	fmt.Fprintln(t.w)
}

func (t *TablePrinter) Flush() {
	t.w.Flush()
}
