package server

// BlockDots is the colour a page gives a block drawn from each of these
// types, in order, with the colour each type wears everywhere else, and
// how many times the page worked a colour out.
func (s *Server) BlockDots(types ...string) (dots, elsewhere []int, worked int) {
	convo := &conversation{}
	for _, name := range types {
		dots = append(dots, s.blockDot(convo, name))
		elsewhere = append(elsewhere, s.dotOf(name))
	}
	return dots, elsewhere, len(convo.dots)
}
