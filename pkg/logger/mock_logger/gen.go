package mock_logger

//go:generate mockgen -typed -destination=mock_logger.gen.go -package=mock_logger ../ Logger
