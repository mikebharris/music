package instruments

import (
	"reflect"
	"testing"

	"github.com/mikebharris/music/music"
	"github.com/stretchr/testify/assert"
)

func Test_newFretboardFromJustScale(t *testing.T) {
	type args struct {
		length  float64
		octaves int
		scale   music.JustScale
		layout  FretLayout
		mode    music.MusicalMode
	}
	tests := []struct {
		name string
		args args
		want Fretboard
	}{
		{
			name: "Test Just Scale Fretboard",
			args: args{
				length:  650.0,
				octaves: 1,
				scale:   music.NewJustIntonationChromaticScaleWithLimit(3),
				layout:  chromaticFretLayout,
			},
			want: Fretboard{
				System:      "3-limit Just Intonation",
				Description: "Chromatic fret positions based on Just Intonation chromatic scale based on 3-limit pure ratios.",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Comment: "Perfect Unison", Interval: "1:1", Cents: 0.0},
					{Position: 72.22, Comment: "Pythagorean (Greater) Major Second", Interval: "9:8", Cents: 203.91000173077498},
					{Position: 162.5, Comment: "Perfect Fourth", Interval: "4:3", Cents: 498.04499913461245},
					{Position: 216.67, Comment: "Perfect Fifth", Interval: "3:2", Cents: 701.9550008653875},
					{Position: 284.38, Comment: "Pythagorean (Lesser) Minor Seventh", Interval: "16:9", Cents: 996.0899982692251},
					{Position: 325, Comment: "Perfect Octave", Interval: "2:1", Cents: 1200.0},
				},
			},
		},
		{
			name: "Test Just Scale Diatonic Fretboard",
			args: args{
				length:  650.0,
				octaves: 2,
				scale:   music.NewJustIntonationChromaticScaleWithLimit(5),
				layout:  diatonicFretLayout,
				mode:    music.IonianMode,
			},
			want: Fretboard{
				System:      "5-limit Just Intonation",
				Description: "Diatonic (Ionian) fret positions based on Just Intonation chromatic scale based on 5-limit pure ratios.",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Comment: "Perfect Unison", Interval: "1:1", Cents: 0},
					{Position: 72.22, Comment: "Pythagorean (Greater) Major Second", Interval: "9:8", Cents: 203.91000173077498},
					{Position: 130, Comment: "Major Third", Interval: "5:4", Cents: 386.31371386483477},
					{Position: 162.5, Comment: "Perfect Fourth", Interval: "4:3", Cents: 498.04499913461245},
					{Position: 216.67, Comment: "Perfect Fifth", Interval: "3:2", Cents: 701.9550008653875},
					{Position: 260, Comment: "Major Sixth", Interval: "5:3", Cents: 884.3587129994474},
					{Position: 303.33, Comment: "Just Major Seventh", Interval: "15:8", Cents: 1088.2687147302222},
					{Position: 325, Comment: "Perfect Octave", Interval: "2:1", Cents: 1200},
					{Position: 361.11, Comment: "Pythagorean (Greater) Major Second", Interval: "9:4", Cents: 1403.910001730775},
					{Position: 390, Comment: "Major Third", Interval: "5:2", Cents: 1586.3137138648349},
					{Position: 406.25, Comment: "Perfect Fourth", Interval: "8:3", Cents: 1698.0449991346125},
					{Position: 433.33, Comment: "Perfect Fifth", Interval: "3:1", Cents: 1901.9550008653875},
					{Position: 455, Comment: "Major Sixth", Interval: "10:3", Cents: 2084.3587129994476},
					{Position: 476.67, Comment: "Just Major Seventh", Interval: "15:4", Cents: 2288.268714730222},
					{Position: 487.5, Comment: "Perfect Octave", Interval: "4:1", Cents: 2400},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewFretboardFromJustScale(tt.args.length, tt.args.octaves, tt.args.scale, tt.args.layout, tt.args.mode); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("newFretboardFromJustScale() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_newFretboardFromTemperedScale(t *testing.T) {
	type args struct {
		length  float64
		octaves int
		scale   music.TemperedScale
		mode    music.MusicalMode
	}
	tests := []struct {
		name string
		args args
		want Fretboard
	}{
		{
			name: "Test Tempered Chromatic Scale Fretboard",
			args: args{
				length:  650.0,
				octaves: 1,
				scale:   music.NewEqualTemperamentScale(12),
			},
			want: Fretboard{
				System:      "Equal Temperament",
				Description: "Chromatic fret positions based on 12-tone equal temperament.",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Interval: "1"},
					{Position: 36.48, Interval: "1.0594630943592953", Cents: 100},
					{Position: 70.92, Interval: "1.122462048309373", Cents: 200},
					{Position: 103.42, Interval: "1.189207115002721", Cents: 300},
					{Position: 134.09, Interval: "1.2599210498948732", Cents: 400},
					{Position: 163.05, Interval: "1.3348398541700344", Cents: 500},
					{Position: 190.38, Interval: "1.414213562373095", Cents: 600},
					{Position: 216.18, Interval: "1.4983070768766815", Cents: 700},
					{Position: 240.53, Interval: "1.5874010519681994", Cents: 800},
					{Position: 263.51, Interval: "1.6817928305074292", Cents: 900},
					{Position: 285.2, Interval: "1.7817974362806788", Cents: 1000},
					{Position: 305.67, Interval: "1.887748625363387", Cents: 1100},
					{Position: 325, Interval: "2", Cents: 1200},
				},
			},
		},
		{
			name: "Test Tempered Chromatic Scale Fretboard with 2 Octaves",
			args: args{
				length:  650.0,
				octaves: 2,
				scale:   music.NewEqualTemperamentScale(2),
			},
			want: Fretboard{
				System:      "Equal Temperament",
				Description: "Chromatic fret positions based on 2-tone equal temperament.",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Interval: "1"},
					{Position: 190.38, Interval: "1.414213562373095", Cents: 600},
					{Position: 325, Interval: "2", Cents: 1200},
					{Position: 420.19, Interval: "1.414213562373095", Cents: 1800},
					{Position: 487.5, Interval: "2", Cents: 2400},
				},
			},
		},
		{
			name: "Test Tempered Diatonic Lydian Scale Fretboard",
			args: args{
				length:  650.0,
				octaves: 1,
				scale:   music.NewEqualTemperamentScale(12),
				mode:    music.LydianMode,
			},
			want: Fretboard{
				System:      "Equal Temperament",
				Description: "Diatonic (Lydian) fret positions based on 12-tone equal temperament.",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Interval: "1"},
					{Position: 70.92, Interval: "1.122462048309373", Cents: 200},
					{Position: 134.09, Interval: "1.2599210498948732", Cents: 400}, // augmented 4th
					{Position: 190.38, Interval: "1.414213562373095", Cents: 600},
					{Position: 216.18, Interval: "1.4983070768766815", Cents: 700},
					{Position: 263.51, Interval: "1.6817928305074292", Cents: 900},
					{Position: 305.67, Interval: "1.887748625363387", Cents: 1100},
					{Position: 325, Interval: "2", Cents: 1200},
				},
			},
		},
		{
			name: "Test Tempered Diatonic Ionian Scale Fretboard",
			args: args{
				length:  650.0,
				octaves: 1,
				scale:   music.NewEqualTemperamentScale(12),
				mode:    music.IonianMode,
			},
			want: Fretboard{
				System:      "Equal Temperament",
				Description: "Diatonic (Ionian) fret positions based on 12-tone equal temperament.",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Interval: "1"},
					{Position: 70.92, Interval: "1.122462048309373", Cents: 200},
					{Position: 134.09, Interval: "1.2599210498948732", Cents: 400},
					{Position: 163.05, Interval: "1.3348398541700344", Cents: 500}, // perfect 4th
					{Position: 216.18, Interval: "1.4983070768766815", Cents: 700},
					{Position: 263.51, Interval: "1.6817928305074292", Cents: 900},
					{Position: 305.67, Interval: "1.887748625363387", Cents: 1100},
					{Position: 325, Interval: "2", Cents: 1200},
				},
			},
		},
		{
			name: "Test Tempered Diatonic Mixolydian Scale Fretboard",
			args: args{
				length:  650.0,
				octaves: 1,
				scale:   music.NewEqualTemperamentScale(12),
				mode:    music.MixolydianMode,
			},
			want: Fretboard{
				System:      "Equal Temperament",
				Description: "Diatonic (Mixolydian) fret positions based on 12-tone equal temperament.",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Interval: "1"},
					{Position: 70.92, Interval: "1.122462048309373", Cents: 200},
					{Position: 134.09, Interval: "1.2599210498948732", Cents: 400},
					{Position: 163.05, Interval: "1.3348398541700344", Cents: 500}, // perfect 4th
					{Position: 216.18, Interval: "1.4983070768766815", Cents: 700},
					{Position: 263.51, Interval: "1.6817928305074292", Cents: 900},
					{Position: 285.2, Interval: "1.7817974362806788", Cents: 1000}, // flattened 7th
					{Position: 325, Interval: "2", Cents: 1200},
				},
			},
		},
		{
			name: "Test Tempered Diatonic Dorian Scale Fretboard",
			args: args{
				length:  650.0,
				octaves: 1,
				scale:   music.NewEqualTemperamentScale(12),
				mode:    music.DorianMode,
			},
			want: Fretboard{
				System:      "Equal Temperament",
				Description: "Diatonic (Dorian) fret positions based on 12-tone equal temperament.",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Interval: "1"},
					{Position: 70.92, Interval: "1.122462048309373", Cents: 200},
					{Position: 103.42, Interval: "1.189207115002721", Cents: 300},  // flattened third
					{Position: 163.05, Interval: "1.3348398541700344", Cents: 500}, // perfect 4th
					{Position: 216.18, Interval: "1.4983070768766815", Cents: 700},
					{Position: 263.51, Interval: "1.6817928305074292", Cents: 900},
					{Position: 285.2, Interval: "1.7817974362806788", Cents: 1000}, // flattened 7th
					{Position: 325, Interval: "2", Cents: 1200},
				},
			},
		},
		{
			name: "Test Tempered Diatonic Aeolian Scale Fretboard",
			args: args{
				length:  650.0,
				octaves: 1,
				scale:   music.NewEqualTemperamentScale(12),
				mode:    music.AeolianMode,
			},
			want: Fretboard{
				System:      "Equal Temperament",
				Description: "Diatonic (Aeolian) fret positions based on 12-tone equal temperament.",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Interval: "1"},
					{Position: 70.92, Interval: "1.122462048309373", Cents: 200},
					{Position: 103.42, Interval: "1.189207115002721", Cents: 300},  // flattened 3rd
					{Position: 163.05, Interval: "1.3348398541700344", Cents: 500}, // perfect 4th
					{Position: 216.18, Interval: "1.4983070768766815", Cents: 700},
					{Position: 240.53, Interval: "1.5874010519681994", Cents: 800}, // flattened 6th
					{Position: 285.2, Interval: "1.7817974362806788", Cents: 1000}, // flattened 7th
					{Position: 325, Interval: "2", Cents: 1200},
				},
			},
		},
		{
			name: "Test Tempered Diatonic Phrygian Scale Fretboard",
			args: args{
				length:  650.0,
				octaves: 1,
				scale:   music.NewEqualTemperamentScale(12),
				mode:    music.PhrygianMode,
			},
			want: Fretboard{
				System:      "Equal Temperament",
				Description: "Diatonic (Phrygian) fret positions based on 12-tone equal temperament.",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Interval: "1"},
					{Position: 36.48, Interval: "1.0594630943592953", Cents: 100},  // flattened 2nd
					{Position: 103.42, Interval: "1.189207115002721", Cents: 300},  // flattened 3rd
					{Position: 163.05, Interval: "1.3348398541700344", Cents: 500}, // perfect 4th
					{Position: 216.18, Interval: "1.4983070768766815", Cents: 700},
					{Position: 240.53, Interval: "1.5874010519681994", Cents: 800}, // flattened 6th
					{Position: 285.2, Interval: "1.7817974362806788", Cents: 1000}, // flattened 7th
					{Position: 325, Interval: "2", Cents: 1200},
				},
			},
		},
		{
			name: "Test Tempered Diatonic Locrian Scale Fretboard",
			args: args{
				length:  650.0,
				octaves: 1,
				scale:   music.NewEqualTemperamentScale(12),
				mode:    music.LocrianMode,
			},
			want: Fretboard{
				System:      "Equal Temperament",
				Description: "Diatonic (Locrian) fret positions based on 12-tone equal temperament.",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Interval: "1"},
					{Position: 36.48, Interval: "1.0594630943592953", Cents: 100},  // flattened 2nd
					{Position: 103.42, Interval: "1.189207115002721", Cents: 300},  // flattened 3rd
					{Position: 163.05, Interval: "1.3348398541700344", Cents: 500}, // perfect 4th
					{Position: 190.38, Interval: "1.414213562373095", Cents: 600},  // diminished 5th
					{Position: 240.53, Interval: "1.5874010519681994", Cents: 800}, // flattened 6th
					{Position: 285.2, Interval: "1.7817974362806788", Cents: 1000}, // flattened 7th
					{Position: 325, Interval: "2", Cents: 1200},
				},
			},
		},
		{
			name: "Test Quarter-Comma Meantone Diatonic Aeolian Scale Fretboard",
			args: args{
				length:  650.0,
				octaves: 1,
				scale:   music.NewMeantoneScale(1, 4, false),
				mode:    music.AeolianMode,
			},
			want: Fretboard{
				System:      "1/4-Comma Meantone",
				Description: "Diatonic (Aeolian) fret positions based on Meantone temperament achieved by narrowing of fifths by 1/4 of a syntonic comma (81/80).",
				ScaleLength: 650.0,
				Frets: []Fret{
					{Position: 0, Interval: "1"},
					{Position: 68.6, Interval: "1.118", Cents: 193.1},     // major 2nd
					{Position: 106.52, Interval: "1.196", Cents: 309.86},  // minor 3rd
					{Position: 163.84, Interval: "1.337", Cents: 502.8},   // perfect 4th
					{Position: 215.22, Interval: "1.495", Cents: 696.17},  // perfect 5th
					{Position: 243.75, Interval: "1.6", Cents: 813.69},    // minor 6th
					{Position: 286.67, Interval: "1.789", Cents: 1006.98}, // minor 7th
					{Position: 325, Interval: "2", Cents: 1200},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewFretboardFromTemperedScale(tt.args.length, tt.args.octaves, tt.args.scale, tt.args.mode); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("newFretboardFromTemperedScale() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStringReturnsFretboardInJsonFormat(t *testing.T) {

	// Given
	f := Fretboard{
		System:      "Equal Temperament",
		Description: "Fret positions based on 12-tone equal temperament.",
		ScaleLength: 650.0,
		Frets: []Fret{
			{Label: "0.00 cents", Position: 0},
			{Label: "100.00 cents", Position: 36.48},
		},
	}

	// When
	returnedJson := f.String()

	// Then
	expectedJson := `{"system": "Equal Temperament", "description": "Fret positions based on 12-tone equal temperament.","scaleLength": 650, "frets": [ {"label": "0.00 cents", "position": 0}, {"label": "100.00 cents", "position": 36.48} ] }`
	assert.JSONEq(t, expectedJson, returnedJson)
}
