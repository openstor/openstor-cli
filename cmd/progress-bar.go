/*
 * MinIO Client (C) 2014, 2015 MinIO, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package cmd

import (
	"runtime"
	"strings"
	"time"

	pb "github.com/cheggaaa/pb/v3"
	"github.com/fatih/color"

	"github.com/openstor/openstor-cli/internal/term"
)

// progress extender.
type progressBar struct {
	bar     *pb.ProgressBar
	caption string
}

// newProgressBar - instantiate a progress bar.
func newProgressBar(total int64) *progressBar {
	// Progress bar specific theme customization.
	term.SetColor("Bar", color.New(color.FgGreen, color.Bold))

	bar := pb.New64(total)
	bar.Set(pb.Bytes, true)
	bar.SetRefreshRate(125 * time.Millisecond)
	bar.SetTemplateString(`{{with string . "prefix"}}{{.}} {{end}}{{bar . "┃" "▓" "█" "░" "┃"}} {{percent . }} {{counters . }} {{speed . }}`)
	bar.Set("prefix", "")
	switch runtime.GOOS {
	case "linux":
		bar.Set(pb.Bytes, true)
	case "darwin":
		bar.Set(pb.Bytes, true)
	default:
		bar.SetTemplateString(`{{with string . "prefix"}}{{.}} {{end}}{{bar . "[=> ]"}} {{percent . }} {{counters . }} {{speed . }}`)
	}
	bar.Start()
	return &progressBar{bar: bar}
}

// SetCaption sets the progress bar caption.
func (p *progressBar) SetCaption(caption string) *progressBar {
	p.caption = caption
	p.bar.Set("prefix", fixateBarCaption(caption, getFixedWidth(p.bar.Width(), 18)))
	return p
}

func (p *progressBar) Set64(length int64) *progressBar {
	p.bar.SetTotal(length)
	return p
}

func (p *progressBar) Read(buf []byte) (n int, err error) {
	n = len(buf)
	p.bar.Add64(int64(n))
	return n, nil
}

func (p *progressBar) SetTotal(total int64) {
	p.bar.SetTotal(total)
}

func (p *progressBar) Total() int64 {
	return p.bar.Total()
}

func (p *progressBar) Get() int64 {
	return p.bar.Current()
}

func (p *progressBar) Set(value int64) {
	if value < 0 {
		value = 0
	}
	if total := p.bar.Total(); total > 0 && value > total {
		value = total
	}
	p.bar.SetCurrent(value)
}

func (p *progressBar) Add(value int64) {
	p.bar.Add64(value)
}

func (p *progressBar) Add64(value int64) {
	p.bar.Add64(value)
}

func (p *progressBar) Update() {
	p.bar.Write()
}

func (p *progressBar) Start() {
	p.bar.Start()
}

func (p *progressBar) Finish() {
	p.bar.Finish()
}

// cursorAnimate - returns a animated rune through read channel for every read.
func cursorAnimate() <-chan string {
	cursorCh := make(chan string)
	var cursors string

	switch runtime.GOOS {
	case "linux":
		cursors = "◐◓◑◒"
	case "darwin":
		cursors = "◐◓◑◒"
	default:
		cursors = "|/-\\"
	}
	go func() {
		for {
			for _, cursor := range cursors {
				cursorCh <- string(cursor)
			}
		}
	}()
	return cursorCh
}

// fixateBarCaption - fancify bar caption based on the terminal width.
func fixateBarCaption(caption string, width int) string {
	switch {
	case len(caption) > width:
		// Trim caption to fit within the screen
		trimSize := len(caption) - width + 3
		if trimSize < len(caption) {
			caption = "..." + caption[trimSize:]
		}
	case len(caption) < width:
		caption += strings.Repeat(" ", width-len(caption))
	}
	return caption
}

// getFixedWidth - get a fixed width based for a given percentage.
func getFixedWidth(width, percent int) int {
	return width * percent / 100
}
