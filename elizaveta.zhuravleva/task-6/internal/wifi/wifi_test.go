package wifi

import (
	"errors"
	"net"
	"reflect"
	"testing"

	wifilib "github.com/mdlayher/wifi"
)

func TestWiFiServiceInterfaces(t *testing.T) {
	firstAddr := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x01}
	secondAddr := net.HardwareAddr{0x02, 0x00, 0x00, 0x00, 0x00, 0x02}

	cases := []struct {
		name       string
		interfaces []*wifilib.Interface
		wantAddrs  []net.HardwareAddr
		wantNames  []string
	}{
		{
			name: "two_interfaces",
			interfaces: []*wifilib.Interface{
				{Name: "wlan0", HardwareAddr: firstAddr},
				{Name: "wlan1", HardwareAddr: secondAddr},
			},
			wantAddrs: []net.HardwareAddr{firstAddr, secondAddr},
			wantNames: []string{"wlan0", "wlan1"},
		},
		{
			name:      "empty_result",
			wantAddrs: []net.HardwareAddr{},
			wantNames: []string{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handle := &MockWiFiHandle{}
			handle.On("Interfaces").Return(tc.interfaces, nil).Twice()
			service := New(handle)

			addrs, err := service.GetAddresses()
			if err != nil || !reflect.DeepEqual(addrs, tc.wantAddrs) {
				t.Errorf("GetAddresses() = (%v, %v), want (%v, nil)", addrs, err, tc.wantAddrs)
			}

			names, err := service.GetNames()
			if err != nil || !reflect.DeepEqual(names, tc.wantNames) {
				t.Errorf("GetNames() = (%v, %v), want (%v, nil)", names, err, tc.wantNames)
			}

			handle.AssertExpectations(t)
		})
	}
}

func TestWiFiServiceInterfacesError(t *testing.T) {
	wantErr := errors.New("interfaces unavailable")
	handle := &MockWiFiHandle{}
	handle.On("Interfaces").Return(nil, wantErr).Twice()
	service := New(handle)

	addrs, err := service.GetAddresses()
	if addrs != nil || !errors.Is(err, wantErr) {
		t.Errorf("GetAddresses() = (%v, %v), want (nil, %v)", addrs, err, wantErr)
	}

	names, err := service.GetNames()
	if names != nil || !errors.Is(err, wantErr) {
		t.Errorf("GetNames() = (%v, %v), want (nil, %v)", names, err, wantErr)
	}

	handle.AssertExpectations(t)
}
