package main

import (
	_ "beegoLearning/routers"

	beego "github.com/beego/beego/v2/server/web"
)

func main() {
	beego.Run()
}
