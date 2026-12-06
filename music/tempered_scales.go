package music

import (
	"fmt"
	"math"
	"slices"
)

type TemperedScale struct {
	system      string
	description string
	algorithm   computeTemperedIntervalsFn
	parameters  []any
}

// NewBachWohltemperierteKlavierScale Bach's Well Temperament as per
// Bach's Extraordinary Temperament: Our Rosetta Stone - Bradley Lehman
// Early Music Volume 33, Number 1, February 2005, pp. 3-23 (Article)
// Reference: https://academic.oup.com/em/article-abstract/33/1/3/535436?redirectedFrom=fulltext
func NewBachWohltemperierteKlavierScale() TemperedScale {
	return TemperedScale{
		system:      "Bach's Well-Tempered Tuning",
		description: "Derived from Lehman's decoding of Bach's Well-Tempered tuning, using sixth-comma, twelfth-comma, and pure fifths.",
		algorithm:   computeBachScale,
	}
}

func NewMeantoneScale(numerator, denominator int, extend bool) TemperedScale {
	var system string
	if extend {
		system = fmt.Sprintf("Extended %d/%d-Comma Meantone", numerator, denominator)
	} else {
		system = fmt.Sprintf("%d/%d-Comma Meantone", numerator, denominator)
	}
	return TemperedScale{
		system:      system,
		description: fmt.Sprintf("Meantone temperament achieved by narrowing of fifths by %d/%d of a syntonic comma (81/80).", numerator, denominator),
		algorithm:   computeGivenMeantoneScale,
		parameters:  []any{float64(numerator), float64(denominator), extend},
	}
}

func NewQuarterCommaMeantoneScale() TemperedScale {
	// legacy
	scale := NewMeantoneScale(1, 4, false)
	scale.system = "Quarter-Comma Meantone"
	scale.description = "Meantone temperament achieved by narrowing of fifths by 0.25 of a syntonic comma (81/80)."
	return scale
}

func NewExtendedQuarterCommaMeantoneScale() TemperedScale {
	scale := NewMeantoneScale(1, 4, true)
	scale.system = "Extended Quarter-Comma Meantone"
	scale.description = "Meantone temperament achieved by narrowing of fifths by 0.25 of a syntonic comma (81/80)."
	return scale
}

func (s TemperedScale) System() string {
	return s.system
}

func (s TemperedScale) Description() string {
	return s.description
}

func (s TemperedScale) Intervals() []TemperedInterval {
	return s.algorithm(s.parameters)
}

func (s TemperedScale) IntervalStrings() []string {
	var result []string
	for _, i := range s.Intervals() {
		result = append(result, i.String())
	}
	return result
}

func (s TemperedScale) ToFrequenciesForTonicOf(tonic float64, octaves uint) []float64 {
	var frequencies []float64
	for octave := uint(0); octave < octaves; octave++ {
		octaveMultiplier := math.Pow(2, float64(octave))
		for _, interval := range s.Intervals() {
			if interval.IsUnison() && octave > 0 {
				continue
			}
			frequencies = append(frequencies, math.Round(octaveMultiplier*tonic*interval.Value()*100)/100)
		}
	}
	return frequencies

}

type computeTemperedIntervalsFn func(parameters []any) []TemperedInterval

func computeGivenMeantoneScale(parameters []any) []TemperedInterval {
	return computeMeantoneScale(parameters[0].(float64)/parameters[1].(float64), parameters[2].(bool))
}

func computeMeantoneScale(fractionOfSyntonicCommaToTemperFifthsBy float64, extendScale bool) []TemperedInterval {
	temperedFifth := PerfectFifth().ToFloat() * math.Pow(SyntonicComma().ToFloat(), -fractionOfSyntonicCommaToTemperFifthsBy)

	var ratiosOfNotesToFundamental = []TemperedInterval{2.0}
	var fifthsFromTonic = 6
	if extendScale {
		fifthsFromTonic = 9
	}

	for i := -fifthsFromTonic; i <= fifthsFromTonic; i++ {
		ratiosOfNotesToFundamental = append(ratiosOfNotesToFundamental, TemperedInterval(toDecimalPlaces(octaveReduceFloat(math.Pow(temperedFifth, float64(i))), 3)))
	}

	slices.Sort(ratiosOfNotesToFundamental)
	return ratiosOfNotesToFundamental
}

func computeExtendedQuarterCommaMeantoneScale([]any) []TemperedInterval {
	return computeMeantoneScale(0.25, true)
}

func octaveReduceFloat(ratio float64) float64 {
	for ratio >= 2.0 || ratio < 1.0 {
		if ratio >= 2.0 {
			ratio /= 2.0
		}
		if ratio < 1.0 {
			ratio *= 2.0
		}
	}
	return ratio
}

func computeBachScale([]any) []TemperedInterval {
	// Narrowing of the fifths as outlined by Lehman
	temperingFractions := []float64{
		0.0,         // Pure fifth
		-1.0 / 12.0, // Twelfth-comma narrowed
		-1.0 / 6.0,  // Sixth-comma narrowed
		0.0,         // Pure fifth
		-1.0 / 6.0,  // Sixth-comma narrowed
		-1.0 / 12.0, // Twelfth-comma narrowed
		0.0,         // Pure fifth
		-1.0 / 6.0,  // Sixth-comma narrowed
		-1.0 / 12.0, // Twelfth-comma narrowed
		0.0,         // Pure fifth
		-1.0 / 6.0,  // Sixth-comma narrowed
		-1.0 / 12.0, // Twelfth-comma narrowed
	}

	// Calculate tempered fifths
	temperedFifths := make([]float64, 12)
	for i := 0; i < 12; i++ {
		temperedFifths[i] = 3.0 / 2.0 * math.Pow(PythagoreanComma().ToFloat(), temperingFractions[i])
	}

	// Derive ratios by walking the circle of fifths
	ratios := make([]float64, 12)
	ratios[0] = 1.0 // Start with the tonic
	for i := 1; i < 12; i++ {
		ratios[i] = ratios[i-1] * temperedFifths[(i-1)%12]
	}

	// Reduce ratios to within the octave [1.0, 2.0)
	for i := range ratios {
		ratios[i] = octaveReduceFloat(ratios[i])
	}

	ratios = append(ratios, 2.0)

	slices.Sort(ratios) // Sort the ratios in ascending order
	var intervals []TemperedInterval
	for _, ratio := range ratios {
		intervals = append(intervals, TemperedInterval(toDecimalPlaces(ratio, 3)))
	}
	return intervals
}

func toDecimalPlaces(v float64, p int) float64 {
	exponent := math.Pow10(p)
	return math.Round(v*exponent) / exponent
}

func NewEqualTemperamentScale(divisionsOfOctave uint) TemperedScale {
	return TemperedScale{
		system:      "Equal Temperament",
		description: fmt.Sprintf("%d-tone equal temperament.", divisionsOfOctave),
		algorithm: func([]any) []TemperedInterval {
			intervals := []TemperedInterval{1.0}
			for i := 1; i <= int(divisionsOfOctave); i++ {
				intervals = append(intervals, TemperedInterval(math.Exp2(float64(i)/float64(divisionsOfOctave))))
			}
			return intervals
		},
	}
}
