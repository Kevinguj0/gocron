func (s *Scheduler) runJob(j *Job) {
	s.mu.Lock()
	if j.shouldRun() {
		j.lastRun = time.Now()
		s.mu.Unlock()
		j.run()
		s.mu.Lock()
	} else {
		s.mu.Unlock()
	}
	s.mu.Unlock()
}