package server

import(
	"redis-lite/internal/set"
)


func (s *Server) AddSetToGlobalSetList(set *set.Set){
	s.Sets[set.Name] = set
}

func (s *Server) FindSetInSetList(Name string)*set.Set {
	val, ok := s.Sets[Name]
	if !ok {
		return nil
	}
	return val
}



func (s *Server) DropSetFromSetlist(setName string) {
	delete(s.Sets, setName)
}



