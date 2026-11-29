package brewer

import (
	"fmt"
	"io"
	"strings"
	"time"

	"brewspresso/internal/config"
	"brewspresso/internal/recipe"
)

// Use the alternate screen so wrapped lines or echoed Enter keys cannot shift
// the next frame. Keep the pour history on the normal screen when we leave.
type dripDisplay struct {
	out     io.Writer
	method  string
	history []string
}

func openDripDisplay(out io.Writer, method string) *dripDisplay {
	fmt.Fprint(out, "\x1b[?1049h\x1b[?25l")
	return &dripDisplay{out: out, method: method}
}

func (d *dripDisplay) close() {
	if d.out == nil {
		return
	}
	fmt.Fprint(d.out, "\x1b[?1049l\x1b[?25h")
	for _, line := range d.history {
		fmt.Fprintln(d.out, line)
	}
	d.out = nil
}

func (d *dripDisplay) draw(kind recipe.StepKind, age time.Duration, volume float64, status string) {
	var frame strings.Builder
	frame.WriteString("\x1b[H\x1b[Jbrewspresso / ")
	switch d.method {
	case config.Espresso:
		frame.WriteString("ESPRESSO\n\n")
		frame.WriteString("   .-----------------.\n   |  (o)  [=]   [ ] |\n   |_____.-._________|\n     ====|_|\n")
		fallingDrop(&frame, kind == recipe.PullShot, age)
		drawMug(&frame, volume)
	case config.AeroPress:
		frame.WriteString("AEROPRESS\n\n")
		drawAeroPress(&frame, kind, age, volume)
	default:
		frame.WriteString("DRIP GUIDE\n\n")
		drawDripper(&frame, kind != 0, age, volume)
	}
	if len(d.history) != 0 {
		fmt.Fprintln(&frame, d.history[len(d.history)-1])
	}
	fmt.Fprintln(&frame, status)
	fmt.Fprint(d.out, frame.String())
}

func drawDripper(frame *strings.Builder, active bool, age time.Duration, volume float64) {
	if !active {
		frame.WriteString("\n\n\n\n\n")
	} else if age < 3*time.Second {
		frame.WriteString("                       .----.\n         __           /      \\__\n        /  \\_________|       |  )\n")
		if (age/(250*time.Millisecond))%2 == 0 {
			frame.WriteString("        :            '-------'-'\n        .\n")
		} else {
			frame.WriteString("        .            '-------'-'\n        :\n")
		}
	} else {
		frame.WriteString("\n\n\n\n\n")
	}
	frame.WriteString("   .-----------.\n    \\ ::::::: /\n     \\       /\n      '-----'\n")
	fallingDrop(frame, active, age)
	frame.WriteString("      .-----.\n     /       \\__\n")
	for row, edge := range []string{"|  )", "| /", "|/"} {
		liquid := "         "
		level := float64(2-row) / 3
		if volume > level {
			liquid = "~~~~~~~~~"
		}
		fmt.Fprintf(frame, "    |%s%s\n", liquid, edge)
	}
	frame.WriteString("     \\_______/\n\n")
}

func fallingDrop(frame *strings.Builder, active bool, age time.Duration) {
	dropRow := -1
	if active {
		dropRow = int(age/(250*time.Millisecond)) % 5
	}
	for row := 0; row < 3; row++ {
		if row == dropRow {
			frame.WriteString("         o\n")
		} else {
			frame.WriteByte('\n')
		}
	}
}

func drawMug(frame *strings.Builder, volume float64) {
	frame.WriteString("    .---------._\n")
	for row, edge := range []string{"|  )", "|_/"} {
		fill := "         "
		if volume > float64(1-row)/2 {
			fill = "~~~~~~~~~"
		}
		fmt.Fprintf(frame, "    |%s%s\n", fill, edge)
	}
	frame.WriteString("     '-------'\n   =============\n\n")
}

func drawAeroPress(frame *strings.Builder, kind recipe.StepKind, age time.Duration, volume float64) {
	switch kind {
	case recipe.AeroSteep, recipe.AeroPressDown:
		position := min(int(volume*3), 2)
		for row := 0; row < 3; row++ {
			switch {
			case row < position:
				frame.WriteByte('\n')
			case row == position:
				frame.WriteString("      =======\n")
			default:
				frame.WriteString("         ||\n")
			}
		}
	default:
		frame.WriteString("\n\n\n")
	}
	if kind == recipe.AeroPrepare {
		frame.WriteString("      .-----.\n      |  :  |\n      |~~~~~|\n      |~~~~~|\n")
	} else {
		frame.WriteString("      .-----.\n      |     |\n")
		for row := 0; row < 2; row++ {
			if kind != 0 && volume < float64(row+1)/2 {
				frame.WriteString("      |~~~~~|\n")
			} else {
				frame.WriteString("      |     |\n")
			}
		}
	}
	frame.WriteString("      '====='\n")
	fallingDrop(frame, kind == recipe.AeroPressDown, age)
	drawMug(frame, volume)
}
