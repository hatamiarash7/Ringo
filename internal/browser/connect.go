package browser

import (
	"fmt"
	"io"
	"os/exec"
	"strings"
)

func connectionMessage(selected row, family string, forward bool) string {
	mode := "no-forward"
	if forward {
		mode = "forward"
	}
	address := "SSH chooses the address"
	if family != "Auto" {
		address = "inventory IP unavailable"
		if ip := selected.node.Text(strings.ToLower(family)); ip != "" {
			address = "inventory IP: " + ip
		}
	}
	return fmt.Sprintf("\nConnecting to node %s in %s mode via %s (%s)", selected.host, mode, family, address)
}

// Bubble Tea runs this command after returning the terminal to the user.
type connectCommand struct {
	*exec.Cmd
	message string
}

func (c *connectCommand) SetStdin(r io.Reader)  { c.Stdin = r }
func (c *connectCommand) SetStdout(w io.Writer) { c.Stdout = w }
func (c *connectCommand) SetStderr(w io.Writer) { c.Stderr = w }

func (c *connectCommand) Run() error {
	if _, err := fmt.Fprintln(c.Stdout, c.message); err != nil {
		return err
	}
	return c.Cmd.Run()
}
