package profile

type Permission string

const (
	Search         Permission = "search_candidates"
	ViewProfile    Permission = "view_candidate_profile"
	ViewResume     Permission = "view_candidate_resume"
	DownloadResume Permission = "download_candidate_resume"
)
