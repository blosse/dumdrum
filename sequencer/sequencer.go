package sequencer

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/gopxl/beep"
	"github.com/gopxl/beep/wav"
)

type DrumSampleBuffer struct {
	Buffer *beep.Buffer
	Format beep.Format
}

type DrumSample struct {
	Name string
	Path string
}

type StepData struct {
	SamplesNames []string
}

type Pattern struct {
	Name string
	Length int
	Steps map[string]StepData
}

type Sequencer struct {
	CurrentStep int
	Length int
	Steps [][]*DrumSampleBuffer
}

// Sequencer methods

func (s *Sequencer) UpdateStep() {
	s.CurrentStep++
	if s.CurrentStep >= s.Length { s.CurrentStep = 0 }
}

func (s *Sequencer) Add(step int, sample *DrumSampleBuffer) {
	// Prob a good idea to check here that a sample doesn't get added twice
	if step <= 0 && step > s.Length {
		log.Println("Step is out off bounds")
		return
	}
	s.Steps[step-1] = append(s.Steps[step-1], sample)
}

func (s *Sequencer) Remove(step int, sample *DrumSampleBuffer) {
	if step <= 0 && step > s.Length {
		log.Println("Step is out off bounds")
		return
	}
	updatedStep := make([]*DrumSampleBuffer, 0)
	for _, s := range(s.Steps[step]) {
		if s != sample {
			updatedStep = append(updatedStep, s)
		}
	}
	s.Steps[step] = updatedStep
}

func  InitSequenceFromPattern(pattern Pattern, sampleMap map[string]*DrumSampleBuffer) Sequencer {
	s := Sequencer{
		CurrentStep: 0,
		Length: pattern.Length,
		Steps: make([][]*DrumSampleBuffer, pattern.Length),
	}
	for stepStr, stepData := range pattern.Steps {
			step, err := strconv.Atoi(stepStr)
			if err != nil {
				log.Printf("Invalid step key: %s", stepStr)
				continue
			}
		for _, name := range stepData.SamplesNames {
			s.Add(step, sampleMap[name])
			}
		}
	return s
}

func (s *Sequencer) GetStepSamples(step int) beep.Streamer {
	stream := []beep.Streamer{}
	for _, s := range(s.Steps[step]) {
		stream = append(stream, s.Buffer.Streamer(0, s.Buffer.Len()))
	}
	return beep.Mix(stream...)

}

// Preset patterns

func SavePatternToFile(pattern Pattern, filename string) error {
	data, err := json.MarshalIndent(pattern,"", "  ")	
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func LoadPatternFromFile(filename string) (Pattern, error) {
	var pattern Pattern
	data, err := os.ReadFile(filename)
	if err != nil {
		return pattern, err
	}
	err = json.Unmarshal(data, &pattern)
	fmt.Printf("Loaded Pattern: %+v\n", pattern)
	return pattern, err
}

func LoadSample(path string) (*DrumSampleBuffer, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	streamer, format, err := wav.Decode(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	defer streamer.Close()

	buffer := beep.NewBuffer(format)
	buffer.Append(streamer)

	drumSample := DrumSampleBuffer{
		Buffer: buffer,
		Format: format,
	}

	return &drumSample, nil
}
