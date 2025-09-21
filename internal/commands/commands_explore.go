package commands

import (
	"errors"
	"fmt"
)

type LocationAreaByNameResponce struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int   `json:"chance"`
				ConditionValues []any `json:"condition_values"`
				MaxLevel        int   `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

func getLocationByName(config *Config, locationName string) (LocationAreaByNameResponce, error) {

	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%v", locationName)
	res, err := getScruct[LocationAreaByNameResponce](url, config)
	return res, err
}

func commandExplore(config *Config, args []string) error {

	if len(args) != 2 {
		return errors.New("expexted one param: explore <area_name>")
	}

	fmt.Println("Exploring pastoria-city-area...")
	locationData, err := getLocationByName(config, args[1])
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, encaunter := range locationData.PokemonEncounters {
		fmt.Printf(" - %v\n", encaunter.Pokemon.Name)
	}

	return nil
}
