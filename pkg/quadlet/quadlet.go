package quadlet

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type Service struct {
	Kind      string            `yaml:"kind"`
	Name      string            `yaml:"name"`
	Instances int               `yaml:"instances"`
	Image     string            `yaml:"image"`
	Ports     []PortMapping     `yaml:"ports"`
	Env       map[string]string `yaml:"env"`
	Storage   []StorageMount    `yaml:"storage"`
}

type PortMapping struct {
	Host      int `yaml:"host"`
	Container int `yaml:"container"`
}

type StorageMount struct {
	Type   string `yaml:"type"`
	Source string `yaml:"source"`
	Target string `yaml:"target"`
}

func GenerateUnit(data []byte) (string, error) {
	var svc Service
	if err := yaml.Unmarshal(data, &svc); err != nil {
		return "", err
	}

	var sb strings.Builder

	// [Unit]
	sb.WriteString("[Unit]\n")
	sb.WriteString(fmt.Sprintf("Description=LNCO Service: %s\n", svc.Name))
	sb.WriteString("After=network-online.target\n")
	sb.WriteString("Wants=network-online.target\n\n")

	// [Container]
	sb.WriteString("[Container]\n")
	sb.WriteString(fmt.Sprintf("Image=%s\n", svc.Image))

	for _, p := range svc.Ports {
		sb.WriteString(fmt.Sprintf("PublishPort=%d:%d\n", p.Host, p.Container))
	}

	for k, v := range svc.Env {
		sb.WriteString(fmt.Sprintf("Environment=\" %s=%s \"\n", k, v))
	}

	for _, s := range svc.Storage {
		if s.Type == "nfs" {
			// For NFS, we might need a separate .volume unit or use a simplified volume mount if pre-mounted.
			// For simplicity in this prototype, we'll assume the host path is the mount point.
			// In a full implementation, this might generate a systemd.mount unit too.
			sb.WriteString(fmt.Sprintf("Volume=%s:%s\n", s.Source, s.Target))
		} else {
			sb.WriteString(fmt.Sprintf("Volume=%s:%s\n", s.Source, s.Target))
		}
	}

	// [Service]
	sb.WriteString("\n[Service]\n")
	sb.WriteString("Restart=always\n")
	sb.WriteString("TimeoutStartSec=900\n")

	// [Install]
	sb.WriteString("\n[Install]\n")
	sb.WriteString("WantedBy=multi-user.target\n")
	sb.WriteString("DefaultInstance=default\n")

	return sb.String(), nil
}
