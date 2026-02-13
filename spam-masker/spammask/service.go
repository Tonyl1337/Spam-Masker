package spammask


type Service struct {
	prod producer
	pres presenter
}

func NewService(p producer, pr presenter) *Service {
	return &Service{prod: p, pres: pr}
}

func (s *Service) Run() error {

	lines, err := s.prod.produce()
	if err != nil {
		return err
	}

	maskedLines := make([]string, len(lines))
	for i, line := range lines {
		maskedLines[i] = maskSpam(line)
	}

	return s.pres.present(maskedLines)
}