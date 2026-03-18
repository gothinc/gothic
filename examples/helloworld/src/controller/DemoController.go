package controller

import "github.com/gothinc/gothic"

type DemoController struct {
	gothic.Controller
}

func (this *DemoController) HelloWorldAction() {
	this.OutputString("hello world")
}
