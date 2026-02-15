package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/dotabuff/manta"
	"github.com/dotabuff/manta/dota"
)

type Pos struct {
	X float32 `json:"X"`
	Y float32 `json:"Y"`
}

type Unit struct {
	Type string `json:"type"`
	Pos  Pos    `json:"pos"`
}

type GameState struct {
	Global struct {
		Time int `json:"time"`
	} `json:"global"`
	Units []Unit `json:"units"`
}

func main() {
	replayFile := flag.String("replay", "", "Path to the Dota 2 replay file (.dem)")
	seconds := flag.Int("seconds", 0, "Game time in seconds to extract state")
	outputFile := flag.String("output", "gamestate.json", "Output JSON file path")
	flag.Parse()

	if *replayFile == "" || *seconds < 0 {
		log.Fatal("Please provide a valid replay file path and non-negative seconds value.")
	}

	f, err := os.Open(*replayFile)
	if err != nil {
		log.Fatalf("Failed to open replay file: %v", err)
	}
	defer f.Close()

	p, err := manta.NewStreamParser(f)
	if err != nil {
		log.Fatalf("Failed to create parser: %v", err)
	}

	targetTime := float32(*seconds)
	state := GameState{}
	state.Global.Time = *seconds
	state.Units = []Unit{} // Initialize to empty slice to avoid null in JSON

	// Register callback for tick messages
	p.Callbacks.OnCNETMsg_Tick(func(m *dota.CNETMsg_Tick) error {
		if m == nil {
			return nil
		}
		currentTick := m.GetTick()
		log.Printf("Current tick: %d", currentTick)

		// Find the GameRules entity
		gameRulesEntities := p.FilterEntity(func(e *manta.Entity) bool {
			return e.GetClassName() == "CDOTAGamerulesProxy"
		})
		if len(gameRulesEntities) == 0 {
			log.Printf("CDOTAGamerulesProxy entity not found at tick %d", currentTick)
			return nil
		}
		gameRules := gameRulesEntities[0]
		if gameRules == nil {
			log.Printf("GameRules entity is nil at tick %d", currentTick)
			return nil
		}

		gameTime, ok := gameRules.GetFloat32("m_pGameRules.m_fGameTime")
		if !ok {
			log.Printf("m_fGameTime property not found at tick %d", currentTick)
			return nil
		}
		if ok {
			log.Printf("OKAY!!")
		}
		log.Printf("Current game time: %.2f at tick %d", gameTime, currentTick)

		if gameTime >= targetTime {
			log.Printf("Reached target time: %.2f at tick %d", gameTime, currentTick)
			// Collect all entities that have positions
			entities := p.FilterEntity(func(ent *manta.Entity) bool { return true })
			log.Printf("Number of entities: %d", len(entities))
			for _, ent := range entities {
				if ent == nil {
					continue
				}
				if ent.Exists("m_vecOrigin.000") && ent.Exists("m_vecOrigin.001") {
					x, okx := ent.GetFloat32("m_vecOrigin.000")
					y, oky := ent.GetFloat32("m_vecOrigin.001")
					if okx && oky {
						unit := Unit{
							Type: ent.GetClassName(),
							Pos: Pos{
								X: x,
								Y: y,
							},
						}
						state.Units = append(state.Units, unit)
						log.Printf("Added unit: %s at (%.2f, %.2f)", ent.GetClassName(), x, y)
					}
				} else {
					log.Printf("Entity without position: %s", ent.GetClassName())
				}
			}
			log.Printf("Total units with position: %d", len(state.Units))

			// Marshal to JSON and write to file
			jsonData, err := json.MarshalIndent(state, "", "  ")
			if err != nil {
				log.Fatalf("Failed to marshal JSON: %v", err)
			}
			if err := os.WriteFile(*outputFile, jsonData, 0644); err != nil {
				log.Fatalf("Failed to write JSON file: %v", err)
			}

			log.Printf("Game state extracted at ~%d seconds (actual game time: %.2f) and saved to %s", *seconds, gameTime, *outputFile)
			return fmt.Errorf("done") // Stop parsing
		}
		return nil
	})

	// Start parsing
	if err := p.Start(); err != nil && err.Error() != "done" {
		log.Fatalf("Parsing failed: %v", err)
	}
}
