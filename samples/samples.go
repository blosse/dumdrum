package samples

import (
	"os"
	"path/filepath"

	"github.com/blosse/dumdrum/sequencer"
	"github.com/gopxl/beep"
	"github.com/gopxl/beep/wav"
)

func LoadSamplePack(path string) (map[string]*sequencer.DrumSampleBuffer, error) {
	samples := make(map[string]*sequencer.DrumSampleBuffer)

	visit := func(path string, d os.DirEntry, err error) error {
		sampleName := d.Name()[:len(d.Name()) - 4]
		if d.Type().IsDir() {
			return nil
		}
		sampleBuffer, err := LoadSample(path)
		samples[sampleName] = sampleBuffer
		return err
	}
	

	err := filepath.WalkDir(path, visit)
	return samples, err
}

func LoadSample(path string) (*sequencer.DrumSampleBuffer, error) {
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

	drumSample := sequencer.DrumSampleBuffer{
		Buffer: buffer,
		Format: format,
	}

	return &drumSample, nil
}
