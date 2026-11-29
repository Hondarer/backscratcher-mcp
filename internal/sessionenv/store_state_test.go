package sessionenv

import "testing"

func TestStoreStartupStates(t *testing.T) {
	s := NewStore()
	if info := s.Info(); info.State != StateReady || info.Source != "" {
		t.Fatalf("initial = %+v", info)
	}
	select {
	case <-s.StartupDone():
	default:
		t.Fatal("barrier must be open without startup initialization")
	}

	s.BeginStartup()
	if info := s.Info(); info.State != StateInitializing || info.Source != SourceStartup {
		t.Fatalf("pending = %+v", info)
	}
	done := s.StartupDone()
	select {
	case <-done:
		t.Fatal("barrier is open while initialization is pending")
	default:
	}
	s.FinishStartup(nil, "boom")
	<-done
	if info := s.Info(); info.State != StateFailed || info.Failure != "boom" || info.Snapshot != nil {
		t.Fatalf("failed = %+v", info)
	}

	snap := &Snapshot{Set: map[string]string{"A": "1"}, Added: []string{"A"}}
	s.Replace(snap)
	if info := s.Info(); info.State != StateReady || info.Source != SourceEnvInit || info.Snapshot != snap || info.Failure != "" {
		t.Fatalf("after env_init = %+v", info)
	}
	s.Clear()
	if info := s.Info(); info.State != StateReady || info.Source != "" || info.Snapshot != nil {
		t.Fatalf("after env_clear = %+v", info)
	}

	s2 := NewStore()
	s2.BeginStartup()
	s2.FinishStartup(snap, "")
	if info := s2.Info(); info.State != StateReady || info.Source != SourceStartup || info.Snapshot != snap {
		t.Fatalf("startup success = %+v", info)
	}
	s2.FinishStartup(nil, "again") // a second finish must not panic on the closed barrier
}
