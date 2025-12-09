package main

import (
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Game states
const (
	STATE_MENU  = 0
	STATE_GAME  = 1
	STATE_PAUSE = 2
)

// Enemy struct
type Enemy struct {
	x, y  float32
	speed float32
	dir   float32
	alive bool
}

func main() {

	const screenW = int32(2560)
	const screenH = int32(1440)

	rl.InitWindow(screenW, screenH, "Vampire Platformer")
	rl.SetExitKey(rl.KeyNull)
	rl.SetTargetFPS(60)

	// ==== AUDIO ==== //
	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()

	menuSelectSound := rl.LoadSound("SFX/vgmenuselect.wav")
	defer rl.UnloadSound(menuSelectSound)

	menuMusic := rl.LoadMusicStream("Music/vampires_piano.wav")
	gameMusic := rl.LoadMusicStream("Music/Vampire_Music.wav")

	rl.PlayMusicStream(menuMusic)
	currentMusic := menuMusic

	defer rl.UnloadMusicStream(menuMusic)
	defer rl.UnloadMusicStream(gameMusic)

	// ==== TEXTURES ==== //
	menuTex := rl.LoadTexture("Backgrounds/Main_Menu.png")
	bg := rl.LoadTexture("Backgrounds/Background.png")
	bats := rl.LoadTexture("Backgrounds/Bats.png")
	mid := rl.LoadTexture("Backgrounds/Midground.png")
	fore := rl.LoadTexture("Backgrounds/Foreground.png")
	garg := rl.LoadTexture("Backgrounds/Gargoyles.png")
	playerTex := rl.LoadTexture("Sprites/Vampire.png")
	attackTex := rl.LoadTexture("Sprites/Vampire_Attack.png")
	ghostTex := rl.LoadTexture("Sprites/Ghost.png")

	defer rl.UnloadTexture(menuTex)
	defer rl.UnloadTexture(bg)
	defer rl.UnloadTexture(bats)
	defer rl.UnloadTexture(mid)
	defer rl.UnloadTexture(fore)
	defer rl.UnloadTexture(garg)
	defer rl.UnloadTexture(playerTex)
	defer rl.UnloadTexture(attackTex)
	defer rl.UnloadTexture(ghostTex)

	// ==== PLAYER DATA ==== //
	frameW := playerTex.Width / 2
	frameH := playerTex.Height
	playerScale := float32(8.0)

	attackFrames := int32(4)
	attackW := attackTex.Width / attackFrames
	attackH := attackTex.Height

	playerX := float32(screenW) * 0.25
	floorY := float32(screenH) - 200
	speed := float32(8.0)

	worldScroll := float32(0)

	facingRight := true

	// ==== ENCOUNTER SYSTEM ==== //
	inCombat := false
	var enemies []Enemy

	// FIX: initialize using worldScroll
	nextEncounterScroll := worldScroll - float32(screenW)*2

	// ==== ATTACK STATE ==== //
	attacking := false
	attackTimer := float32(0)

	// ==== MENU ==== //
	gameState := STATE_MENU

	for !rl.WindowShouldClose() {

		rl.UpdateMusicStream(currentMusic)

		// ======================
		// MAIN MENU
		// ======================
		if gameState == STATE_MENU {

			rl.BeginDrawing()
			rl.ClearBackground(rl.Black)

			rl.DrawTexturePro(
				menuTex,
				rl.NewRectangle(0, 0, float32(menuTex.Width), float32(menuTex.Height)),
				rl.NewRectangle(0, 0, float32(screenW), float32(screenH)),
				rl.NewVector2(0, 0),
				0,
				rl.White,
			)

			// Player sprite on menu
			mfw := playerTex.Width / 2
			mfh := playerTex.Height

			scale := float32(8)
			menuX := float32(screenW)/2 - float32(mfw)*scale/2
			menuY := float32(screenH)/2 - 200

			srcMenu := rl.NewRectangle(0, 0, float32(mfw), float32(mfh))
			destMenu := rl.NewRectangle(menuX, menuY, float32(mfw)*scale, float32(mfh)*scale)

			rl.DrawTexturePro(playerTex, srcMenu, destMenu, rl.NewVector2(0, 0), 0, rl.White)

			rl.DrawText("PRESS ENTER TO START", 800, 1100, 60, rl.White)
			rl.DrawText("PRESS ESC TO QUIT", 900, 1180, 40, rl.White)

			rl.EndDrawing()

			if rl.IsKeyPressed(rl.KeyEnter) {
				rl.PlaySound(menuSelectSound)
				time.Sleep(150 * time.Millisecond)

				gameState = STATE_GAME

				rl.StopMusicStream(currentMusic)
				currentMusic = gameMusic
				rl.PlayMusicStream(currentMusic)
			}
			if rl.IsKeyPressed(rl.KeyEscape) {
				rl.PlaySound(menuSelectSound)
				time.Sleep(150 * time.Millisecond)
				return
			}

			continue
		}

		// ======================
		// PAUSE
		// ======================
		if gameState == STATE_PAUSE {

			rl.BeginDrawing()
			rl.ClearBackground(rl.Fade(rl.Black, 0.7))
			rl.DrawText("PAUSED", 900, 400, 80, rl.White)
			rl.DrawText("ENTER = Resume", 900, 550, 40, rl.White)
			rl.DrawText("M = Main Menu", 900, 620, 40, rl.White)
			rl.DrawText("ESC = Quit", 900, 690, 40, rl.White)
			rl.EndDrawing()

			if rl.IsKeyPressed(rl.KeyEnter) {
				rl.PlaySound(menuSelectSound)
				rl.ResumeMusicStream(currentMusic)
				time.Sleep(150 * time.Millisecond)
				gameState = STATE_GAME
			}
			if rl.IsKeyPressed(rl.KeyM) {
				rl.PlaySound(menuSelectSound)
				time.Sleep(150 * time.Millisecond)

				gameState = STATE_MENU

				rl.StopMusicStream(currentMusic)
				currentMusic = menuMusic
				rl.PlayMusicStream(currentMusic)
			}
			if rl.IsKeyPressed(rl.KeyEscape) {
				rl.PlaySound(menuSelectSound)
				time.Sleep(150 * time.Millisecond)
				return
			}
			continue
		}

		// ======================
		// GAMEPLAY
		// ======================
		if rl.IsKeyPressed(rl.KeyEscape) {
			rl.PlaySound(menuSelectSound)
			rl.PauseMusicStream(currentMusic)
			time.Sleep(150 * time.Millisecond)
			gameState = STATE_PAUSE
		}

		// Track facing direction
		if rl.IsKeyDown(rl.KeyD) {
			facingRight = true
		}
		if rl.IsKeyDown(rl.KeyA) {
			facingRight = false
		}

		// Movement
		if inCombat {
			if rl.IsKeyDown(rl.KeyD) {
				playerX += speed
			}
			if rl.IsKeyDown(rl.KeyA) {
				playerX -= speed
			}

			pw := float32(frameW) * playerScale
			if playerX < 100 {
				playerX = 100
			}
			if playerX+pw > float32(screenW)-100 {
				playerX = float32(screenW) - 100 - pw
			}

		} else {
			if rl.IsKeyDown(rl.KeyD) {
				worldScroll -= speed
			}
			if rl.IsKeyDown(rl.KeyA) {
				worldScroll += speed
			}
		}

		if rl.IsKeyDown(rl.KeyW) {
			floorY -= 4
		}
		if rl.IsKeyDown(rl.KeyS) {
			floorY += 4
		}

		if floorY < float32(screenH)-500 {
			floorY = float32(screenH) - 500
		}
		if floorY > float32(screenH)+50 {
			floorY = float32(screenH) + 50
		}

		// Encounter trigger
		if !inCombat && worldScroll <= nextEncounterScroll {
			inCombat = true
			enemies = enemies[:0]

			ghostCount := 2
			if rl.GetRandomValue(0, 100) > 70 {
				ghostCount = 3
			}

			for i := 0; i < ghostCount; i++ {
				ex := float32(screenW)*0.55 + float32(i)*150
				ey := floorY - 150 - float32(i)*40
				dir := float32(1)
				if rl.GetRandomValue(0, 1) == 0 {
					dir = -1
				}
				enemies = append(enemies, Enemy{
					x:     ex,
					y:     ey,
					speed: 2 + float32(i),
					dir:   dir,
					alive: true,
				})
			}
		}

		// ATTACK
		if inCombat && !attacking && rl.IsKeyPressed(rl.KeySpace) {
			attacking = true
			attackTimer = 0
		}

		if attacking {
			attackTimer += rl.GetFrameTime()
			if attackTimer > 0.60 { // duration of animation
				attacking = false

				// kill first alive enemy
				for i := range enemies {
					if enemies[i].alive {
						enemies[i].alive = false
						break
					}
				}
			}
		}

		// Enemy movement
		if inCombat {
			for i := range enemies {
				e := &enemies[i]
				if !e.alive {
					continue
				}

				e.x += e.speed * e.dir

				if e.x < 150 {
					e.x = 150
					e.dir *= -1
				}
				if e.x > float32(screenW)-150 {
					e.x = float32(screenW) - 150
					e.dir *= -1
				}
			}

			// Check all dead
			allDead := true
			for _, e := range enemies {
				if e.alive {
					allDead = false
					break
				}
			}
			if allDead {
				inCombat = false
				nextEncounterScroll = worldScroll - float32(screenW)*1.5
			}
		}

		// ======================
		// DRAWING
		// ======================

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		drawTiledLayer(bg, worldScroll*0.2, 240, 2.0)
		drawTiledLayer(bats, worldScroll*0.4, 200, 2.0)
		drawTiledLayer(mid, worldScroll*0.7, 50, 2.0)
		drawTiledLayer(fore, worldScroll*1.0, 840, 2.0)

		// PLAYER DRAW
		if attacking {
			aFrame := int32(attackTimer*6) % attackFrames

			src := rl.NewRectangle(
				float32(aFrame)*float32(attackW),
				0,
				float32(attackW),
				float32(attackH),
			)

			if !facingRight {
				src.Width = -float32(attackW)
				src.X = float32(attackW) * float32(aFrame+1)
			}

			dest := rl.NewRectangle(
				playerX,
				floorY-float32(attackH)*playerScale,
				float32(attackW)*playerScale,
				float32(attackH)*playerScale,
			)

			rl.DrawTexturePro(attackTex, src, dest, rl.NewVector2(0, 0), 0, rl.White)

		} else {
			frame := int32(rl.GetTime()*4) % 2

			src := rl.NewRectangle(
				float32(frame*frameW),
				0,
				float32(frameW),
				float32(frameH),
			)

			if !facingRight {
				src.Width = -float32(frameW)
				src.X = float32(frameW) * float32(frame+1)
			}

			dest := rl.NewRectangle(
				playerX,
				floorY-float32(frameH)*playerScale,
				float32(frameW)*playerScale,
				float32(frameH)*playerScale,
			)

			rl.DrawTexturePro(playerTex, src, dest, rl.NewVector2(0, 0), 0, rl.White)
		}

		// GHOSTS
		if inCombat {
			ghostFrames := int32(10)
			ghostFrameW := float32(ghostTex.Width) / float32(ghostFrames)
			ghostFrameH := float32(ghostTex.Height)
			ghostFrame := int32(rl.GetTime()*6) % ghostFrames

			for _, e := range enemies {
				if !e.alive {
					continue
				}

				src := rl.NewRectangle(
					float32(ghostFrame)*ghostFrameW,
					0,
					ghostFrameW,
					ghostFrameH,
				)

				scale := float32(3)

				dest := rl.NewRectangle(
					e.x,
					e.y,
					ghostFrameW*scale,
					ghostFrameH*scale,
				)

				rl.DrawTexturePro(
					ghostTex,
					src,
					dest,
					rl.NewVector2((ghostFrameW*scale)/2, (ghostFrameH*scale)/2),
					0,
					rl.White,
				)
			}
		}

		// FOREGROUND
		drawTiledLayer(garg, worldScroll*1.0, 100, 2.0)

		rl.DrawText("Press ESC to pause", 20, 20, 30, rl.White)

		if inCombat {
			rl.DrawText("COMBAT! SPACE = Attack", 20, 60, 30, rl.White)
		}

		rl.EndDrawing()
	}
}

func drawTiledLayer(tex rl.Texture2D, scroll float32, y float32, scale float32) {
	screenW := float32(rl.GetScreenWidth())
	texW := float32(tex.Width) * scale

	for scroll < -texW {
		scroll += texW
	}
	for scroll > 0 {
		scroll -= texW
	}

	for x := scroll; x < screenW+texW; x += texW {
		rl.DrawTextureEx(tex, rl.NewVector2(x, y), 0, scale, rl.White)
	}
}
