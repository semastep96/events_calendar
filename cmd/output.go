package cmd

import (
	"fmt"
	"time"
)

const outputDateFormat string = "2006-01-02 15:04"

func (c *Cmd) handleErr(e error) {
	c.log.add(logRecord{LogType: logErr, Str: e.Error(), Date: time.Now()})
	fmt.Println(e)
}

func (c *Cmd) output(msg string) {
	c.log.add(logRecord{LogType: logOutput, Str: msg, Date: time.Now()})
	fmt.Println(msg)
}
