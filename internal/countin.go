package internal

import "errors"

// GenerateCountin creates the 2-measure intro buffer
func (g *Generator) GenerateCountin(samplesPerBeat int, accentClickAsset *Sample, clickAsset *Sample, target *Sample, gain float64) error {
	if g.CountInBars != 0 && g.CountInBars != 2 {
		return errors.New("CountInBars must be between 0 or 2.")
	}

	// Measure 0: Two Half Notes (Beat 1 and Beat 3)
	// Measure 1: Four Quarter Notes (Beat 1, 2, 3, 4)
	
	// Map of beats to trigger: [Measure][Beat]
	timeline := [][]bool{
		{true, false, true, false}, // Measure 0
		{true, true, true, true},   // Measure 1
	}

	for m, beats := range timeline {
		for b, active := range beats {
			if !active {
				continue
			}
			
			offset := (m * g.BeatsPerBar * samplesPerBeat) + (b * samplesPerBeat)
			
			asset := clickAsset
			if b == 0 {
				asset = accentClickAsset
			}

			err := target.MixIn(asset, offset, gain)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
