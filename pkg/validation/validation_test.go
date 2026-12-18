package main

import (
	"strings"
	"testing"

	utilities "github.com/rancher/kontainer-driver-metadata/pkg"
	"github.com/rancher/kontainer-driver-metadata/pkg/data"
)

func TestValidateRancherCompatibility(t *testing.T) {
	const validMin = "v2.15.0-alpha1"
	const validMax = "v2.15.99"

	for _, distro := range []struct{ name, version string }{
		{utilities.K3S, "v1.36.7+k3s1"},
		{utilities.RKE2, "v1.36.7+rke2r1"},
	} {
		t.Run(distro.name, func(t *testing.T) {
			catalog := func(minimum, maximum interface{}) data.Data {
				release := map[string]interface{}{
					"version":         distro.version,
					"featureVersions": map[string]interface{}{"encryption-key-rotation": "v1.25.0"},
				}
				if minimum != nil {
					release["minChannelServerVersion"] = minimum
				}
				if maximum != nil {
					release["maxChannelServerVersion"] = maximum
				}
				metadata := map[string]interface{}{"releases": []interface{}{release}}
				if distro.name == utilities.RKE2 {
					return data.Data{RKE2: metadata}
				}
				return data.Data{K3S: metadata}
			}
			released := catalog(validMin, validMax)
			for _, tt := range []struct {
				name    string
				minimum interface{}
				maximum interface{}
				wantErr string
			}{
				{"valid prerelease", validMin, validMax, ""},
				{"equal bounds", "v2.15.0", " 2.15 ", ""},
				{"missing minimum", nil, validMax, "minChannelServerVersion"},
				{"missing maximum", validMin, nil, "maxChannelServerVersion"},
				{"empty minimum", "", validMax, "minChannelServerVersion"},
				{"non-string minimum", true, validMax, "minChannelServerVersion"},
				{"malformed maximum", validMin, "v2.15.x", "maxChannelServerVersion"},
				{"reversed bounds", "v2.15.0", validMin, "minChannelServerVersion"},
			} {
				t.Run(tt.name, func(t *testing.T) {
					err := validate(catalog(tt.minimum, tt.maximum), released)
					if tt.wantErr == "" {
						if err != nil {
							t.Fatalf("valid compatibility bounds rejected: %v", err)
						}
						return
					}
					if err == nil || !strings.Contains(err.Error(), tt.wantErr) || !strings.Contains(err.Error(), distro.version) {
						t.Fatalf("wanted an error naming release %s and field %s, got %v", distro.version, tt.wantErr, err)
					}
				})
			}
		})
	}
}
