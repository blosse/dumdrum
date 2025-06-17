package sequencer

import (
	"log"
	"os"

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
	Steps map[int]StepData
}
type Sequencer struct {
	CurrentStep int
	NumSteps int
	Steps [8][]*DrumSampleBuffer
}

func (s *Sequencer) UpdateStep() {
	s.CurrentStep++
	if s.CurrentStep >= s.NumSteps { s.CurrentStep = 0 }
}

func (s *Sequencer) Add(step int, sample *DrumSampleBuffer) {
	// Prob a good idea to check here that a sample doesn't get added twice
	if step <= 0 && step > s.NumSteps {
		log.Println("Step is out off bounds")
		return
	}
	s.Steps[step-1] = append(s.Steps[step-1], sample)
}

func (s *Sequencer) Remove(step int, sample *DrumSampleBuffer) {
	if step <= 0 && step > s.NumSteps {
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

func (s *Sequencer) GetStepSamples(step int) beep.Streamer {
	stream := []beep.Streamer{}
	for _, s := range(s.Steps[step]) {
		stream = append(stream, s.Buffer.Streamer(0, s.Buffer.Len()))
	}
	return beep.Mix(stream...)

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
