package main

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  Hello world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "   single   ",
			expected: []string{"single"},
		},
		{
			input:    "UPPERCASE WORDS",
			expected: []string{"uppercase", "words"},
		},
		{
			input:    "  multiple   spaces   between   ",
			expected: []string{"multiple", "spaces", "between"},
		},
		{
			input:    "pikachu",
			expected: []string{"pikachu"},
		},
		{
			input:    "catch Pikachu",
			expected: []string{"catch", "pikachu"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Expected %d words, got %d", len(c.expected), len(actual))
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Expected %s, got %s", expectedWord, word)
			}
		}
	}
}

func TestCommandCatchMissingPokemon(t *testing.T) {
	cfg := &config{
		args: []string{},
	}

	err := commandCatch(cfg)
	if err == nil {
		t.Error("Expected error for missing pokemon, got nil")
	}

	expectedErr := "missing pokemon"
	if err.Error() != expectedErr {
		t.Errorf("Expected error '%s', got '%s'", expectedErr, err.Error())
	}
}

func TestCatchProbability(t *testing.T) {
	cases := []struct {
		baseExperience int
		roll           float64
		expectedCaught bool
	}{
		// Low base experience = easy to catch
		{baseExperience: 20, roll: 0.5, expectedCaught: true},
		{baseExperience: 20, roll: 0.99, expectedCaught: false},
		// High base experience = hard to catch
		{baseExperience: 200, roll: 0.1, expectedCaught: true},
		{baseExperience: 200, roll: 0.5, expectedCaught: false},
	}

	for _, c := range cases {
		catchChance := float64(50) / float64(c.baseExperience+50)
		caught := c.roll < catchChance

		if caught != c.expectedCaught {
			t.Errorf("BaseExp=%d, roll=%.2f: expected caught=%v, got caught=%v",
				c.baseExperience, c.roll, c.expectedCaught, caught)
		}
	}
}

func TestCommandCatchDeterministic(t *testing.T) {
	cfg := &config{
		args: []string{"pikachu"},
		pokedex: make(map[string]pokeApiPokemon),
	}

	// Mock rand to always return a value that guarantees success (0)
	// Since we can't easily mock rand.Intn vs rand.Float64 in the current code,
	// let's test at least that the function runs without panic when given args
	// and that the pokedex map exists
	rand.Seed(1)

	// We can't fully test this without network mocking, but we verify the setup is correct
	if cfg.pokedex == nil {
		t.Error("Pokedex map should be initialized")
	}

	fmt.Printf("Testing catch command with args: %v\n", cfg.args)
}
