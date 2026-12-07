package main

import (
	"image/color"

	"github.com/achetronic/wizgo/pkg/wizgo"
)

type DiscoveredBulb struct {
	IP  string
	MAC string
}

type registrationResponse struct {
	Result struct {
		MAC     string `json:"mac"`
		Success bool   `json:"success"`
	} `json:"result"`
}

type Settings struct {
	Lights []Light `json:"lights"`
}

type Light struct {
	ID        int64
	Name      string
	IP        string
	MAC       string
	Color     color.Color
	WizClient wizgo.WizClient
}

type Scene struct {
}
