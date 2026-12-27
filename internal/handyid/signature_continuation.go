package handyid

import (
	"errors"
	"fmt"
	"math/big"
)

// readabilityContinuation counts and unranks readability-valid suffix strings
// appended to an already-consumed prefix (for example an unsigned ID followed
// by a short signature tag). It uses the original configured limits, so the
// complete final string (prefix + suffix) obeys every rule.
type readabilityContinuation struct {
	p        *readabilityPlan
	tail     string // fixed suffix appended after the continuation (e.g. checksum)
	memo     map[continuationDPKey]*big.Int
	memoComp map[compressedKey]*big.Int
}

type continuationDPKey struct {
	rem     int
	lastRaw int
	runLen  int
	acState int
	counts  string
}

func newReadabilityContinuationWithTail(p *readabilityPlan, tail string) *readabilityContinuation {
	return &readabilityContinuation{
		p:        p,
		tail:     tail,
		memo:     make(map[continuationDPKey]*big.Int),
		memoComp: make(map[compressedKey]*big.Int),
	}
}

func (c *readabilityContinuation) newState() readabilityState {
	st := readabilityState{lastRaw: -1}
	if c.p.configuredMaxOccurrences > 0 {
		st.counts = make([]byte, c.p.base)
	}
	return st
}

func (c *readabilityContinuation) nextState(st readabilityState, raw int) (readabilityState, bool) {
	p := c.p
	if raw < 0 || raw >= p.base {
		return st, false
	}
	if p.configuredMaxOccurrences > 0 && int(st.counts[raw]) >= p.configuredMaxOccurrences {
		return st, false
	}
	if st.lastRaw == raw && st.runLen >= p.configuredMaxConsecutive {
		return st, false
	}
	next := st
	if p.configuredMaxOccurrences > 0 {
		next.counts = append([]byte(nil), st.counts...)
		next.counts[raw]++
	}
	if st.lastRaw == raw {
		next.runLen = st.runLen + 1
	} else {
		next.runLen = 1
	}
	next.lastRaw = raw
	if p.ac != nil {
		next.acState = p.ac.next[st.acState][raw]
		if p.ac.terminal[next.acState] {
			return st, false
		}
	}
	return next, true
}

func (c *readabilityContinuation) stateAfterString(s string) (readabilityState, error) {
	p := c.p
	st := c.newState()
	for i := 0; i < len(s); i++ {
		raw := int(p.rawIndex[s[i]])
		next, ok := c.nextState(st, raw)
		if !ok || raw < 0 {
			return readabilityState{}, fmt.Errorf("%w: character %q at position %d violates readability rules",
				ErrReadabilityViolation, s[i], i+1)
		}
		st = next
	}
	return st, nil
}

func (c *readabilityContinuation) count(rem int, st readabilityState) *big.Int {
	p := c.p
	if rem == 0 {
		if c.tail == "" {
			return big.NewInt(1)
		}
		for i := 0; i < len(c.tail); i++ {
			raw := int(p.rawIndex[c.tail[i]])
			next, ok := c.nextState(st, raw)
			if !ok || raw < 0 {
				return new(big.Int)
			}
			st = next
		}
		return big.NewInt(1)
	}
	if c.tail == "" && p.configuredMaxOccurrences > 0 && p.ac == nil {
		if st.lastRaw < 0 {
			total := new(big.Int)
			for raw := 0; raw < p.base; raw++ {
				next, ok := c.nextState(st, raw)
				if ok {
					total.Add(total, c.count(rem-1, next))
				}
			}
			return total
		}
		maxOcc := p.configuredMaxOccurrences
		hist := make([]byte, maxOcc+1)
		for raw := 0; raw < p.base; raw++ {
			if raw == st.lastRaw {
				continue
			}
			remaining := maxOcc - int(st.counts[raw])
			if remaining < 0 {
				remaining = 0
			}
			hist[remaining]++
		}
		lastCap := maxOcc - int(st.counts[st.lastRaw])
		if lastCap < 0 {
			lastCap = 0
		}
		return c.countCompressedCfg(rem, lastCap, st.runLen, string(hist))
	}
	return c.countGeneralCfg(rem, st.lastRaw, st.runLen, st.acState, st.counts)
}

func (c *readabilityContinuation) countCompressedCfg(rem, lastCap, runLen int, hist string) *big.Int {
	p := c.p
	key := compressedKey{rem: rem, lastCap: lastCap, runLen: runLen, hist: hist}
	if memo, ok := c.memoComp[key]; ok {
		return memo
	}
	if rem == 0 {
		one := big.NewInt(1)
		c.memoComp[key] = one
		return one
	}
	result := new(big.Int)
	if lastCap > 0 && runLen < p.configuredMaxConsecutive {
		result.Add(result, c.countCompressedCfg(rem-1, lastCap-1, runLen+1, hist))
	}
	buckets := []byte(hist)
	for remaining := 1; remaining <= p.configuredMaxOccurrences; remaining++ {
		choices := int(buckets[remaining])
		if choices == 0 {
			continue
		}
		nextHist := append([]byte(nil), buckets...)
		nextHist[remaining]--
		nextHist[lastCap]++
		sub := c.countCompressedCfg(rem-1, remaining-1, 1, string(nextHist))
		contribution := new(big.Int).Mul(sub, big.NewInt(int64(choices)))
		result.Add(result, contribution)
	}
	c.memoComp[key] = result
	return result
}

func (c *readabilityContinuation) countGeneralCfg(rem, lastRaw, runLen, acState int, counts []byte) *big.Int {
	p := c.p
	key := continuationDPKey{rem: rem, lastRaw: lastRaw, runLen: runLen, acState: acState}
	if p.configuredMaxOccurrences > 0 {
		key.counts = string(counts)
	}
	if memo, ok := c.memo[key]; ok {
		return memo
	}
	if rem == 0 {
		if c.tail == "" {
			one := big.NewInt(1)
			c.memo[key] = one
			return one
		}
		st := readabilityState{lastRaw: lastRaw, runLen: runLen, acState: acState}
		if p.configuredMaxOccurrences > 0 {
			st.counts = append([]byte(nil), counts...)
		}
		for i := 0; i < len(c.tail); i++ {
			raw := int(p.rawIndex[c.tail[i]])
			next, ok := c.nextState(st, raw)
			if !ok || raw < 0 {
				zero := new(big.Int)
				c.memo[key] = zero
				return zero
			}
			st = next
		}
		one := big.NewInt(1)
		c.memo[key] = one
		return one
	}
	result := new(big.Int)
	var nextCounts []byte
	for raw := 0; raw < p.base; raw++ {
		if p.configuredMaxOccurrences > 0 && int(counts[raw]) >= p.configuredMaxOccurrences {
			continue
		}
		if lastRaw == raw && runLen >= p.configuredMaxConsecutive {
			continue
		}
		nextAC := 0
		if p.ac != nil {
			nextAC = p.ac.next[acState][raw]
			if p.ac.terminal[nextAC] {
				continue
			}
		}
		nextRun := 1
		if lastRaw == raw {
			nextRun = runLen + 1
		}
		var childCounts []byte
		if p.configuredMaxOccurrences > 0 {
			nextCounts = append(nextCounts[:0], counts...)
			nextCounts[raw]++
			childCounts = nextCounts
		}
		result.Add(result, c.countGeneralCfg(rem-1, raw, nextRun, nextAC, childCounts))
	}
	c.memoGeneralSet(key, result)
	return result
}

func (c *readabilityContinuation) memoGeneralSet(key continuationDPKey, value *big.Int) {
	c.memo[key] = value
}

func (c *readabilityContinuation) unrank(rank *big.Int, length int, alphabet string, st readabilityState) (string, error) {
	if rank == nil || rank.Sign() < 0 {
		return "", ErrExhausted
	}
	total := c.count(length, st)
	if rank.Cmp(total) >= 0 {
		return "", ErrExhausted
	}
	remaining := new(big.Int).Set(rank)
	out := make([]byte, length)
	for pos := 0; pos < length; pos++ {
		chosen := false
		for i := 0; i < len(alphabet); i++ {
			ch := alphabet[i]
			raw := int(c.p.rawIndex[ch])
			next, ok := c.nextState(st, raw)
			if !ok || raw < 0 {
				continue
			}
			cnt := c.count(length-pos-1, next)
			if remaining.Cmp(cnt) < 0 {
				out[pos] = ch
				st = next
				chosen = true
				break
			}
			remaining.Sub(remaining, cnt)
		}
		if !chosen {
			return "", errors.New("handyid: internal signature suffix unrank failed")
		}
	}
	if remaining.Sign() != 0 {
		return "", errors.New("handyid: internal signature suffix rank leftover")
	}
	return string(out), nil
}
