package observability

// processReading is what the platform says of this process: its resident
// size, CPU time, physical footprint and peak footprint, each with whether
// the platform gave it.
type processReading struct {
	rss         uint64
	rssOK       bool
	cpuSeconds  float64
	cpuOK       bool
	footprint   uint64
	footprintOK bool
	peak        uint64
	peakOK      bool
}

// readProcess asks the platform for the process's readings.
func readProcess() processReading {
	rss, rssOK, cpuSeconds, cpuOK := processUsage()
	footprint, footprintOK, peak, peakOK := processFootprint()
	return processReading{rss: rss, rssOK: rssOK, cpuSeconds: cpuSeconds,
		cpuOK: cpuOK, footprint: footprint, footprintOK: footprintOK,
		peak: peak, peakOK: peakOK}
}

// add puts each reading in its gauge or counter beside a flag saying whether
// the platform gave it, and gives a value only where it did.
func (reading processReading) add(gauges, counters map[string]float64) {
	availability(gauges, "process_resident_memory", reading.rssOK, float64(reading.rss))
	if reading.cpuOK {
		gauges["process_cpu_available"] = 1
		counters["process_cpu_seconds_total"] = reading.cpuSeconds
	} else {
		gauges["process_cpu_available"] = 0
	}
	availability(gauges, "process_physical_footprint", reading.footprintOK, float64(reading.footprint))
	availability(gauges, "process_peak_physical_footprint", reading.peakOK, float64(reading.peak))
}

// availability sets name_available to one or nought, and name_bytes to the
// value only where it is one.
func availability(gauges map[string]float64, name string, available bool, value float64) {
	if available {
		gauges[name+"_available"] = 1
		gauges[name+"_bytes"] = value
		return
	}
	gauges[name+"_available"] = 0
}
