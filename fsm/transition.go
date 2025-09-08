package fsm

import "errors"

var transitions = map[string]map[string]string{
	"pending":    {"start": "running"},
	"running":    {"stop": "stopped", "reboot": "running", "terminate": "terminated"},
	"stopped":    {"start": "running", "terminate": "terminated"},
	"terminated": {},
}

func IsValidTransition(currentState, action string) bool {
	nextState, exists := transitions[currentState][action]
	return exists && nextState != ""
}

func GetNextState(currentState, action string) (string, error) {
	nextState, exists := transitions[currentState][action]
	if !exists || nextState == "" {
		return "", errors.New("invalid state transition")
	}
	return nextState, nil
}
