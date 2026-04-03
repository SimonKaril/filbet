package modules

type BrandType struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

func BrandList() ([]BrandType, error) {

	brand := []BrandType{
		BrandType{
			Id:   "0",
			Name: "filbet",
		},
		BrandType{
			Id:   "1",
			Name: "filplay",
		},
	}

	return brand, nil
}
