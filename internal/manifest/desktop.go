package manifest

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Contributions describes optional integrations exposed to an embedding desktop.
type Contributions struct {
	DesktopActions []DesktopAction `json:"desktopActions,omitempty"`
}

func (c *Contributions) UnmarshalJSON(data []byte) error {
	type fields Contributions
	var value struct {
		DesktopActions json.RawMessage `json:"desktopActions"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if string(value.DesktopActions) == "null" {
		return fmt.Errorf("contributes.desktopActions must be an array")
	}
	return json.Unmarshal(data, (*fields)(c))
}

// DesktopAction adds an action to the named desktop menus.
type DesktopAction struct {
	ID        string   `json:"id"`
	Label     string   `json:"label"`
	Locations []string `json:"locations"`
}

func (m *Manifest) validateDesktopActions() error {
	if m.Contributes == nil || len(m.Contributes.DesktopActions) == 0 {
		return nil
	}
	const field = "manifest.json: contributes.desktopActions"
	if m.Entry.Web == "" {
		return fmt.Errorf("%s requires entry.web", field)
	}
	seenIDs := make(map[string]bool)
	for index, action := range m.Contributes.DesktopActions {
		if strings.TrimSpace(action.ID) == "" || seenIDs[action.ID] {
			return fmt.Errorf("%s[%d]: missing or duplicate id %q", field, index, action.ID)
		}
		seenIDs[action.ID] = true
		if strings.TrimSpace(action.Label) == "" || len(action.Locations) == 0 {
			return fmt.Errorf("%s[%d]: label and locations are required", field, index)
		}
		for _, location := range action.Locations {
			switch location {
			case "files.context", "files.more", "terminal.menu", "terminalSessions.row":
			default:
				return fmt.Errorf("%s[%d]: unknown location %q", field, index, location)
			}
		}
	}
	return nil
}
