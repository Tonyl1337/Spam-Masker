package spammask 

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)


type mockProducer struct {
	mock.Mock
}

func (m *mockProducer) produce() ([]string, error) {
	args := m.Called()
	return args.Get(0).([]string), args.Error(1)
}

type mockPresenter struct {
	mock.Mock
}

func (m *mockPresenter) present(lines []string) error {
	args := m.Called(lines)
	return args.Error(0)
}

func TestService_Run_Success(t *testing.T) {
	prod := new(mockProducer)
	pres := new(mockPresenter)

	inputLines := []string{
		"Visit http://evil.com today",
		"No link here",
		"http://spam.net/page",
	}

	expectedMasked := []string{
		"Visit http://******** today",
		"No link here",
		"http://*************",
	}


	prod.On("produce").Return(inputLines, nil)
	pres.On("present", expectedMasked).Return(nil)

	svc := NewService(prod, pres)

	
	err := svc.Run()


	assert.NoError(t, err)
	prod.AssertExpectations(t)
	pres.AssertExpectations(t)
}

func TestService_Run_ProducerError(t *testing.T) {
	prod := new(mockProducer)
	pres := new(mockPresenter)

	prod.On("produce").Return([]string(nil), assert.AnError)

	svc := NewService(prod, pres)

	err := svc.Run()

	assert.Error(t, err)
	assert.Equal(t, assert.AnError, err)

	// Presenter не должен быть вызван
	pres.AssertNotCalled(t, "present")
	prod.AssertExpectations(t)
}

func TestService_Run_PresenterError(t *testing.T) {
	prod := new(mockProducer)
	pres := new(mockPresenter)

	input := []string{"http://test.com"}
	masked := []string{"http://********"}

	prod.On("produce").Return(input, nil)
	pres.On("present", masked).Return(assert.AnError)

	svc := NewService(prod, pres)

	err := svc.Run()

	assert.Error(t, err)
	assert.Equal(t, assert.AnError, err)

	prod.AssertExpectations(t)
	pres.AssertExpectations(t)
}

func TestService_Run_EmptyInput(t *testing.T) {
	prod := new(mockProducer)
	pres := new(mockPresenter)

	prod.On("produce").Return([]string{}, nil)
	pres.On("present", []string{}).Return(nil)

	svc := NewService(prod, pres)

	err := svc.Run()

	assert.NoError(t, err)
	prod.AssertExpectations(t)
	pres.AssertExpectations(t)
}

func TestService_Run_OnlyHTTPPrefix(t *testing.T) {
	prod := new(mockProducer)
	pres := new(mockPresenter)

	input := []string{"Check this: http://"}
	expected := []string{"Check this: http://"}

	prod.On("produce").Return(input, nil)
	pres.On("present", expected).Return(nil)

	svc := NewService(prod, pres)

	err := svc.Run()

	assert.NoError(t, err)
	prod.AssertExpectations(t)
	pres.AssertExpectations(t)
}