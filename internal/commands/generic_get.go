package commands

import "encoding/json"

func getScruct[T any](url string, config *Config) (zeroRes T, err error) {
	data, err := config.getData(url)
	if err != nil {
		return zeroRes, err
	}

	var res T
	if err := json.Unmarshal(data, &res); err != nil {
		return zeroRes, err
	}

	return res, nil
}
