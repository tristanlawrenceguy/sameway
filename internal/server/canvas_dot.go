package server

// blockDot is the colour of the list a block is drawn from (dotOf), worked
// out once for each type on a page. Which colour a type wears depends on
// which lists are in the navigation, and an empty list is in it or not by
// who made it, which is read from the log: asked again for every block, a
// Home of 118 blocks, 55 of them drawn from a list, read the log some 300
// times and took 1.6 seconds, 1.1 of them here. A page asks once for tasks
// however many lists of tasks it holds.
func (s *Server) blockDot(convo *conversation, typeName string) int {
	if n, ok := convo.dots[typeName]; ok {
		return n
	}
	if convo.dots == nil {
		convo.dots = map[string]int{}
	}
	n := s.dotOf(typeName)
	convo.dots[typeName] = n
	return n
}
