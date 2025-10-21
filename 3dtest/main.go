package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	rl.InitWindow(800, 600, "raylib-go - Model with lighting shader (no texture)")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	camera := rl.Camera{
		Position:   rl.NewVector3(4.0, 2.0, 4.0),
		Target:     rl.NewVector3(0.0, 1.0, 0.0),
		Up:         rl.NewVector3(0.0, 1.0, 0.0),
		Fovy:       45.0,
		Projection: rl.CameraPerspective,
	}

	// Load model (no texture)
	model := rl.LoadModel("assets/barrel.glb")
	defer rl.UnloadModel(model)

	// Load the custom lighting shader
	shader := rl.LoadShader("lighting.vs", "lighting.fs")
	defer rl.UnloadShader(shader)

	model.Materials.Shader = shader

	// Set shader uniforms
	lightDirLoc := rl.GetShaderLocation(shader, "lightDir")
	baseColorLoc := rl.GetShaderLocation(shader, "baseColor")
	ambientColorLoc := rl.GetShaderLocation(shader, "ambientColor")

	lightDir := []float32{0.0, -1.0, -1.0}
	rl.SetShaderValue(shader, lightDirLoc, lightDir, rl.ShaderUniformVec3)

	rl.SetShaderValue(shader, baseColorLoc, []float32{1.0, 0.3, 0.2, 1.0}, rl.ShaderUniformVec4) // red-ish
	rl.SetShaderValue(shader, ambientColorLoc, []float32{0.2, 0.2, 0.2, 1.0}, rl.ShaderUniformVec4)

	position := rl.NewVector3(0.0, 0.0, 0.0)

	for !rl.WindowShouldClose() {
		// Update position based on input
		if rl.IsKeyDown(rl.KeyRight) {
			position.X += 0.1
		}
		if rl.IsKeyDown(rl.KeyLeft) {
			position.X -= 0.1
		}
		if rl.IsKeyDown(rl.KeyUp) {
			position.Z -= 0.1 // move forward (Z usually goes into screen)
		}
		if rl.IsKeyDown(rl.KeyDown) {
			position.Z += 0.1 // move backward
		}
		if rl.IsKeyDown(rl.KeyW) {
			position.Y += 0.1 // move up
		}
		if rl.IsKeyDown(rl.KeyS) {
			position.Y -= 0.1 // move down
		}

		// rl.UpdateCamera(&camera, rl.CameraOrbital)

		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)

		rl.BeginMode3D(camera)

		rl.DrawModel(model, position, 1.0, rl.White)
		rl.DrawGrid(10, 1.0)

		rl.EndMode3D()

		rl.DrawText("Model with lighting (no texture)", 10, 10, 20, rl.DarkGray)
		rl.EndDrawing()
	}
}
