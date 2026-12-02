package randname

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
	"sync"
	"unicode"

	"github.com/marstr/collection/v2"
)

// AdjNounFormat combines an adjective, noun, and number into a formatted name.
// AdjNoun passes a number from 0 to 99, inclusive.
type AdjNounFormat func(string, string, int) string

// AdjNoun generates a random adjective, noun, and number from 0 to 99, inclusive.
// Its zero value is ready to use and generates PascalCase names like BigCloud09.
type AdjNoun struct {
	// Adjectives supplies the adjective dictionary. Nil uses the embedded defaults;
	// a non-nil empty dictionary omits the adjective.
	Adjectives *collection.Dictionary
	// Format controls Generate's output. Nil uses FormatPascalCaseAdjNoun.
	Format AdjNounFormat
	// Nouns supplies the noun dictionary. Nil uses the embedded defaults;
	// a non-nil empty dictionary omits the noun.
	Nouns *collection.Dictionary
	// RandGenerator supplies randomness. Nil uses crypto/rand.Reader.
	RandGenerator io.Reader
}

var defaultFormat AdjNounFormat = FormatPascalCaseAdjNoun
var defaultRandGenerator io.Reader = rand.Reader

// NewAdjNounFromReaders creates a new instance of AdjNoun that is populated with adjectives and nouns that are
// read in from io.Readers that contain one word per line.
// It uses PascalCase formatting and crypto/rand.Reader.
func NewAdjNounFromReaders(ctx context.Context, adjectives, nouns io.Reader) (*AdjNoun, error) {
	adjDict, err := collection.NewDictionaryFromReader(ctx, adjectives)
	if err != nil {
		return nil, err
	}

	nounDict, err := collection.NewDictionaryFromReader(ctx, nouns)
	if err != nil {
		return nil, err
	}

	return &AdjNoun{
		Adjectives:    adjDict,
		Nouns:         nounDict,
		RandGenerator: defaultRandGenerator,
		Format:        defaultFormat,
	}, nil
}

// NewAdjNounFromFilenames creates a new instance of AdjNoun that is populated with adjectives and nouns that are
// read in from files that contain one word per line.
// It uses PascalCase formatting and crypto/rand.Reader.
func NewAdjNounFromFilenames(ctx context.Context, adjectives, nouns string) (*AdjNoun, error) {
	adjFilehandle, err := os.Open(adjectives)
	if err != nil {
		return nil, err
	}
	defer adjFilehandle.Close()

	nounFilehandle, err := os.Open(nouns)
	if err != nil {
		return nil, err
	}
	defer nounFilehandle.Close()

	return NewAdjNounFromReaders(ctx, adjFilehandle, nounFilehandle)
}

func defaultBuilder(words *string) func() *collection.Dictionary {
	var loader sync.Once
	defaultDictionary := &collection.Dictionary{}
	return func() *collection.Dictionary {
		loader.Do(func() {
			reader := strings.NewReader(*words)
			var word string
			for {
				if _, err := fmt.Fscanln(reader, &word); err != nil {
					break
				}

				defaultDictionary.Add(word)
			}
			*words = ""
		})
		return defaultDictionary
	}
}

//go:embed adjectives.txt
var defaultAdjectives string

//go:embed nouns.txt
var defaultNouns string

var getDefaultAdjectives = defaultBuilder(&defaultAdjectives)
var getDefaultNouns = defaultBuilder(&defaultNouns)

// Generate returns a random name using the embedded dictionaries and PascalCase
// formatting, like BigCloud09. The number ranges from 00 to 99, inclusive.
//
// In the unlikely event of an error, and empty string will be returned.
func Generate() string {
	return AdjNoun{}.Generate()
}

// GeneratePascalCase returns a random name using the embedded dictionaries,
// formatted like BigCloud09, with a number from 00 to 99, inclusive.
// 
// In the unlikely event of an error, an empty string will be returned.
func GeneratePascalCase() string {
	return AdjNoun{}.GeneratePascalCase()
}

// GenerateCamelCase returns a random name using the embedded dictionaries,
// formatted like bigCloud09, with a number from 00 to 99, inclusive.
//
// In the unlikely event of an error, an empty string will be returned.
func GenerateCamelCase() string {
	return AdjNoun{}.GenerateCamelCase()
}

// GenerateHyphened returns a random name using the embedded dictionaries,
// formatted like big-cloud-09, with a number from 00 to 99, inclusive.
//
// In the unlikely event of an error, an empty string will be returned.
func GenerateHyphened() string {
	return AdjNoun{}.GenerateHyphened()
}

// Generate returns a random name using the generator's dictionaries, randomness,
// and Format. A nil Format uses PascalCase, like BigCloud09.
// The number passed to Format ranges from 0 to 99, inclusive.
//
// In the unlikely event of an error, an empty string will be returned.
func (adNoun AdjNoun) Generate() string {
	var err error
	var adjective, noun string
	var digit int

	if adNoun.Format == nil {
		adNoun.Format = defaultFormat
	}

	adjective, err = adNoun.getAdjective()
	if err != nil {
		return ""
	}

	noun, err = adNoun.getNoun()
	if err != nil {
		return ""
	}

	digit, err = adNoun.getDigit()
	if err != nil {
		return ""
	}

	return adNoun.Format(adjective, noun, digit)
}

// GeneratePascalCase returns a random name using the generator's dictionaries
// and randomness, formatted like BigCloud09, with a number from 00 to 99, inclusive.
// It ignores Format without changing it.
//
// In the unlikely event of an error, an empty string will be returned.
func (adNoun AdjNoun) GeneratePascalCase() string {
	var err error
	var adjective, noun string
	var digit int

	adjective, err = adNoun.getAdjective()
	if err != nil {
		return ""
	}

	noun, err = adNoun.getNoun()
	if err != nil {
		return ""
	}

	digit, err = adNoun.getDigit()
	if err != nil {
		return ""
	}

	return FormatPascalCaseAdjNoun(adjective, noun, digit)
}

// GenerateCamelCase returns a random name using the generator's dictionaries
// and randomness, formatted like bigCloud09, with a number from 00 to 99, inclusive.
// It ignores Format without changing it.
//
// In the unlikely event of an error, an empty string will be returned.
func (adNoun AdjNoun) GenerateCamelCase() string {
	var err error
	var adjective, noun string
	var digit int

	adjective, err = adNoun.getAdjective()
	if err != nil {
		return ""
	}

	noun, err = adNoun.getNoun()
	if err != nil {
		return ""
	}

	digit, err = adNoun.getDigit()
	if err != nil {
		return ""
	}

	return FormatCamelCaseAdjNoun(adjective, noun, digit)
}

// GenerateHyphened returns a random name using the generator's dictionaries
// and randomness, formatted like big-cloud-09, with a number from 00 to 99, inclusive.
// It ignores Format without changing it.
//
// In the unlikely event of an error, an empty string will be returned.
func (adNoun AdjNoun) GenerateHyphened() string {
	var err error
	var adjective, noun string
	var digit int

	adjective, err = adNoun.getAdjective()
	if err != nil {
		return ""
	}

	noun, err = adNoun.getNoun()
	if err != nil {
		return ""
	}

	digit, err = adNoun.getDigit()
	if err != nil {
		return ""
	}

	return FormatHyphenedAdjNoun(adjective, noun, digit)
}

// getAdjective selects a random word from the Adjectives member of an AdjNoun.
// If there are no words in the Adjectives dictionary, the empty string is
// returned with no error.
func (adNoun AdjNoun) getAdjective() (string, error) {
	if adNoun.Adjectives == nil {
		adNoun.Adjectives = getDefaultAdjectives()
	}
	if collection.Any[string](adNoun.Adjectives) {
		if adNoun.RandGenerator == nil {
			adNoun.RandGenerator = defaultRandGenerator
		}
		randomLocation, err := rand.Int(adNoun.RandGenerator, big.NewInt(adNoun.Adjectives.Size()))
		if err != nil {
			return "", err
		}
		return collection.ElementAt[string](adNoun.Adjectives, uint(randomLocation.Uint64())), nil
	}
	return "", nil
}

// getNoun selects a random word from the Nouns member of an AdjNoun.
// If there are no words in the Nouns dictionary, the empty string is returned with no error.
func (adNoun AdjNoun) getNoun() (string, error) {
	if adNoun.Nouns == nil {
		adNoun.Nouns = getDefaultNouns()
	}
	if collection.Any[string](adNoun.Nouns) {
		if adNoun.RandGenerator == nil {
			adNoun.RandGenerator = defaultRandGenerator
		}
		position, err := rand.Int(adNoun.RandGenerator, big.NewInt(adNoun.Nouns.Size()))
		if err != nil {
			return "", err
		}
		return collection.ElementAt[string](adNoun.Nouns, uint(position.Uint64())), nil
	}
	return "", nil
}

// getDigit selects a random number in the range [0,99]
func (adNoun AdjNoun) getDigit() (int, error) {
	if adNoun.RandGenerator == nil {
		adNoun.RandGenerator = defaultRandGenerator
	}
	result, err := rand.Int(adNoun.RandGenerator, big.NewInt(100))
	if err != nil {
		return 0, err
	}
	return int(result.Int64()), nil
}

// FormatCamelCaseAdjNoun formats an adjective, noun, and number like bigCloud09.
// Nonnegative numbers are zero-padded to at least two decimal digits.
func FormatCamelCaseAdjNoun(adjective, noun string, digit int) string {
	pascal := FormatPascalCaseAdjNoun(adjective, noun, digit)
	return strings.ToLower(pascal[:1]) + pascal[1:]
}

// FormatPascalCaseAdjNoun formats an adjective, noun, and number like BigCloud09.
// Nonnegative numbers are zero-padded to at least two decimal digits.
func FormatPascalCaseAdjNoun(adjective, noun string, digit int) string {
	builder := bytes.Buffer{}
	if len(adjective) > 0 {
		builder.WriteRune(unicode.ToUpper(rune(adjective[0])))
		builder.WriteString(strings.ToLower(adjective[1:]))
	}

	if len(noun) > 0 {
		builder.WriteRune(unicode.ToUpper(rune(noun[0])))
		builder.WriteString(strings.ToLower(noun[1:]))
	}

	fmt.Fprintf(&builder, "%02d", digit)

	return builder.String()
}

// FormatHyphenedAdjNoun formats an adjective, noun, and number like big-cloud-09.
// Nonnegative numbers are zero-padded to at least two decimal digits.
func FormatHyphenedAdjNoun(adjective, noun string, digit int) string {
	builder := bytes.Buffer{}
	if len(adjective) > 0 {
		builder.WriteString(strings.ToLower(adjective))
		builder.WriteRune('-')
	}
	if len(noun) > 0 {
		builder.WriteString(strings.ToLower(noun))
		builder.WriteRune('-')
	}
	builder.WriteString(fmt.Sprintf("%02d", digit))

	return builder.String()
}
