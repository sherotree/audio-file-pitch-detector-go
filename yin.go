package pitchdetector

import "math"

// yinPitch estimates the fundamental frequency of a mono frame using the
// YIN algorithm (de Cheveigné & Kawahara, 2002).
// Returns frequency in Hz and a confidence in [0,1] (1 − CMND at τ).
// Unvoiced frames return freq 0.
func yinPitch(frame []float64, sampleRate int, threshold, minHz, maxHz float64) (freq, confidence float64) {
	n := len(frame)
	if n < 4 || sampleRate <= 0 {
		return 0, 0
	}
	half := n / 2
	diff := make([]float64, half)

	// Step 1: difference function
	for tau := 1; tau < half; tau++ {
		sum := 0.0
		for i := 0; i < half; i++ {
			delta := frame[i] - frame[i+tau]
			sum += delta * delta
		}
		diff[tau] = sum
	}

	// Step 2: cumulative mean normalized difference
	cmnd := make([]float64, half)
	cmnd[0] = 1
	running := 0.0
	for tau := 1; tau < half; tau++ {
		running += diff[tau]
		if running == 0 {
			cmnd[tau] = 1
		} else {
			cmnd[tau] = diff[tau] * float64(tau) / running
		}
	}

	tauMin := 2
	tauMax := half - 1
	if maxHz > 0 {
		t := int(math.Floor(float64(sampleRate) / maxHz))
		if t > tauMin {
			tauMin = t
		}
	}
	if minHz > 0 {
		t := int(math.Ceil(float64(sampleRate) / minHz))
		if t < tauMax {
			tauMax = t
		}
	}
	if tauMin >= tauMax {
		return 0, 0
	}

	// Step 3: absolute threshold — first dip below threshold
	tauEst := -1
	for tau := tauMin; tau < tauMax; tau++ {
		if cmnd[tau] < threshold {
			for tau+1 < tauMax && cmnd[tau+1] < cmnd[tau] {
				tau++
			}
			tauEst = tau
			break
		}
	}
	if tauEst < 0 {
		return 0, 0
	}

	confidence = 1.0 - cmnd[tauEst]
	if confidence < 0 {
		confidence = 0
	}

	// Step 4: parabolic interpolation
	betterTau := float64(tauEst)
	if tauEst > 0 && tauEst < half-1 {
		s0 := cmnd[tauEst-1]
		s1 := cmnd[tauEst]
		s2 := cmnd[tauEst+1]
		denom := 2*s1 - s2 - s0
		if denom != 0 {
			betterTau = float64(tauEst) + (s0-s2)/(2*denom)
		}
	}
	if betterTau <= 0 {
		return 0, confidence
	}

	freq = float64(sampleRate) / betterTau
	if math.IsNaN(freq) || math.IsInf(freq, 0) || freq < minHz || freq > maxHz {
		return 0, confidence
	}
	return freq, confidence
}
