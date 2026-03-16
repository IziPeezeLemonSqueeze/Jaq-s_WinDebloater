package main

import (
	"fmt"
)

type DebloatMessage struct{ Err error }

func RunDebloat() DebloatMessage {

	fmt.Println("STO CAZZOOOOOOOOOOOOOO!")

	err := SaveProfileEdited()

	err = LaunchCommands()

	return DebloatMessage{Err: err}
}
