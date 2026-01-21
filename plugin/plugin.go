package main

import (
	"fmt"

	"github.com/netmaxt3r/gplugin/api"
)

type SamplePlugin struct{}

func (p *SamplePlugin) Name() string {
	return "Sample Plugin"
}

func (p *SamplePlugin) Run() {
	fmt.Println("Sample Plugin is running x")
}

func New() api.Plugin {
	return &SamplePlugin{}
}
