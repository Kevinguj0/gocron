func TestScheduler_SelfRemovingJob(t *testing.T) {
	s := NewScheduler(time.UTC)
	
	var job *Job
	var err error
	
	job, err = s.Every(10).Milliseconds().Do(func() {
		if job != nil {
			err := s.RemoveJob(job)
			if err != nil {
				t.Errorf("failed to remove job: %v", err)
			}
		}
	})
	if err != nil {
			t.Fatalf("failed to schedule job: %v", err)
	}

	s.StartAsync()
	
	time.Sleep(100 * time.Millisecond)
	
	if len(s.Jobs()) != 0 {
		t.Errorf("expected 0 jobs, got %d", len(s.Jobs()))
	}
	
	s.Stop()
}