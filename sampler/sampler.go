package sampler


import (
	"os"
	"github.com/gopxl/beep"
	"github.com/gopxl/beep/wav"
	"github.com/blosse/dumdrum/sequencer"
)

func LoadSample(path string) (*sequencer.DrumSample, error) {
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
	
	drumSample := sequencer.DrumSample{
		Buffer: buffer,
		Format: format,
	}

	return &drumSample, nil
}
