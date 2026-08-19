package domain

type Region struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Parent  string `json:"parent,omitempty"`
	Climate string `json:"climate"`
	Active  bool   `json:"active"`
}

func (r Region) IsRoot() bool   { return r.Parent == "" }
func (r Region) IsUsable() bool { return r.Active && r.Code != "" && r.Name != "" }
func (r Region) Child(code, name string) Region {
	return Region{Code: code, Name: name, Parent: r.Code, Climate: r.Climate, Active: r.Active}
}
func (r Region) Deactivate() Region { r.Active = false; return r }
func (r Region) Activate() Region   { r.Active = true; return r }
func RegionPath(regions []Region, code string) []string {
	path := make([]string, 0)
	current := code
	for len(current) > 0 {
		path = append([]string{current}, path...)
		next := ""
		for _, region := range regions {
			if region.Code == current {
				next = region.Parent
				break
			}
		}
		current = next
	}
	return path
}
func ActiveRegions(regions []Region) []Region {
	result := make([]Region, 0, len(regions))
	for _, region := range regions {
		if region.IsUsable() {
			result = append(result, region)
		}
	}
	return result
}
