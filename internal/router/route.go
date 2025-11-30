package router

type Route struct {
	parent *Route
	path   string
}

func NewRoute() *Route {
	return &Route{path: ""}
}

func (r *Route) BuildPath() string {
	if r.parent == nil {
		return r.path
	}
	return r.parent.BuildPath() + r.path
}

func (r *Route) AddRoute(path string, fn func(pattern string, route *Route)) {
	fn(r.BuildPath()+path, &Route{parent: r, path: path})
}
