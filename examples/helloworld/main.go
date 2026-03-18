package main

import (
	"github.com/gothinc/gothic"
	"helloapp/src/controller"
)

func main() {
	gothic.Application.AddController(&controller.DemoController{})
	gothic.Application.Run()
}
