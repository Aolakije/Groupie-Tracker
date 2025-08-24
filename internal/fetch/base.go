package fetch

import "net/url"

const baseURL = "https://groupietrackers.herokuapp.com/api"

func join(paths ...string) string {
	u := baseURL
	for _, p := range paths {
		if len(u) > 0 && u[len(u)-1] == '/' {
			u += p
		} else {
			u += "/" + p
		}
	}
	return u
}

func safeQuery(u string, q map[string]string) string {
	parsed, err := url.Parse(u)
	if err != nil {
		return u
	}
	values := parsed.Query()
	for k, v := range q {
		values.Set(k, v)
	}
	parsed.RawQuery = values.Encode()
	return parsed.String()
}
