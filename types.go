package main

type pagination struct {
	Page    int `json:"page"`
	Pages   int `json:"pages"`
	PerPage int `json:"per_page"`
	Items   int `json:"items"`
}

type identityResp struct {
	Username string `json:"username"`
}

type basicInformation struct {
	Title   string `json:"title"`
	Year    int    `json:"year"`
	Artists []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Formats []struct {
		Name         string   `json:"name"`
		Descriptions []string `json:"descriptions"`
	} `json:"formats"`
	Labels []struct {
		Name  string `json:"name"`
		Catno string `json:"catno"`
	} `json:"labels"`
	Genres []string `json:"genres"`
	Styles []string `json:"styles"`
}

type wantsResp struct {
	Pagination pagination `json:"pagination"`
	Wants      []wantItem `json:"wants"`
}

type wantItem struct {
	ID               int              `json:"id"`
	DateAdded        string           `json:"date_added"`
	Rating           int              `json:"rating"`
	BasicInformation basicInformation `json:"basic_information"`
}

type collectionResp struct {
	Pagination pagination           `json:"pagination"`
	Releases   []collectionInstance `json:"releases"`
}

type collectionInstance struct {
	ID               int              `json:"id"`
	InstanceID       int              `json:"instance_id"`
	FolderID         int              `json:"folder_id"`
	DateAdded        string           `json:"date_added"`
	Rating           int              `json:"rating"`
	BasicInformation basicInformation `json:"basic_information"`
}

type ReleaseDetail struct {
	ReleaseID int
	Artist    string
	Title     string
	Year      int
	Format    string
	Label     string
	Genre     string
	Added     string
	Rating    int
}
