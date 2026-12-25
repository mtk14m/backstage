package booking

type Store interface {
	Save(booking Booking) error
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) BuySeat(concertID, seatID, userID string) error {
	booking := Booking{
		ConcertID: concertID,
		SeatID:    seatID,
		UserID:    userID,
	}
	err := s.store.Save(booking)
	return err
}
