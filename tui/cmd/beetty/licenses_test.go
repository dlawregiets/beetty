package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintLicensesListsBeettyAndModuleLicenses(t *testing.T) {
	var out bytes.Buffer
	printLicenses(&out)
	text := out.String()
	for _, want := range []string{
		"Apache License, Version 2.0",
		"Go standard library",
		"github.com/eclipse/paho.mqtt.golang",
		"Eclipse Distribution License",
		"github.com/charmbracelet/bubbletea",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("--licenses output is missing %q", want)
		}
	}
}
