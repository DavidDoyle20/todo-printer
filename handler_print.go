package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/kenshaw/escpos"
)

type Printer struct {
	Printer *escpos.Escpos
}

func printHandler(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}

	var params parameters
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, "could not decode json body")
		return
	}

	// create printer
	printerIP := "192.168.0.169:9100"
	conn, err := net.Dial("tcp", printerIP)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	p := Printer{Printer: escpos.New(conn)}
	defer p.Printer.End()

	p.SetupPrinter()

	switch t := params.Type; t {
	case "todo":
		p.PrintRaw([]byte{0xF8, '\n'}, 8, 8)
	}

	p.PrintText(params.Text, 2, 2)

	p.Printer.FormfeedN(5)
	p.Printer.Cut()
	respondWithJSON(w, 200, nil)
}

func (p *Printer) SetupPrinter() error {
	p.Printer.Init()

	p.Printer.WriteRaw([]byte{0x1D, 0x4C, 0xD8, 0x00}) // Left margin = 216 dots (~27mm)
	p.Printer.WriteRaw([]byte{0x1B, 0x74, 0x00})
	p.Printer.SetSmooth(1)
	p.Printer.SetAlign("center")
	p.Printer.SetFont("C")

	return nil
}

func (p *Printer) PrintText(text string, height, width uint8) error {
	const maxWidth = 20
	lines := wordWrap(text, maxWidth)
	p.Printer.SetFontSize(height, width)
	p.Printer.SetFont("B")
	for _, line := range lines {
		p.Printer.Write(line + "\n")
	}
	p.Printer.Formfeed()
	return nil
}

func (p *Printer) PrintRaw(text []byte, height, width uint8) error {
	p.Printer.SetFontSize(height, width)
	p.Printer.SetFont("B")
	p.Printer.WriteRaw(text)
	p.Printer.Formfeed()
	return nil
}

func wordWrap(text string, maxWidth int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{}
	}

	var lines []string
	line := words[0]

	for _, word := range words[1:] {
		if len(line)+1+len(word) > maxWidth {
			lines = append(lines, line)
			line = word
		} else {
			line += " " + word
		}
	}
	lines = append(lines, line)
	return lines
}
