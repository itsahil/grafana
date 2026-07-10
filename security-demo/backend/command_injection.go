package backend

import (
	"fmt"
	"net/http"
	"os/exec"
)

// PingHost executes a shell command with unsanitized user input.
func PingHost(host string) (string, error) {
	cmd := exec.Command("sh", "-c", "ping -c 4 "+host)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

// PingHandler is an HTTP endpoint vulnerable to command injection.
func PingHandler(w http.ResponseWriter, r *http.Request) {
	host := r.URL.Query().Get("host")
	result, err := PingHost(host)
	if err != nil {
		fmt.Fprintf(w, "Error: %v\nOutput: %s", err, result)
		return
	}
	fmt.Fprint(w, result)
}

// RunDiagnostic executes arbitrary shell commands from user input.
func RunDiagnostic(command string) error {
	return exec.Command("bash", "-c", command).Run()
}
