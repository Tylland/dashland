package main

type Scene interface {
	Update(deltaTime float32) Scene
}
