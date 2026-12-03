package model

import (
	"sync"
	"testing"
)

// A manager that computed an interface before its library linked keeps returning
// that one after another manager publishes its own.
func TestManagerKeepsItsInterfaceAfterPublish(t *testing.T) {
	x, _ := concurrencyWorld(t)
	c := x.ClassElement("C").(ClassElementImpl)
	early := NewInheritanceManager3()
	own := early.GetInterface(c)
	MarkLinked(x.TestLibrary())
	late := NewInheritanceManager3()
	if published := late.GetInterface(c); published == own {
		t.Fatal("test setup: the late manager reused the early interface")
	}
	if got := early.GetInterface(c); got != own {
		t.Fatal("the early manager switched to the published interface")
	}
}

// Managers racing to publish an interface all end up with the winner's, and
// each returns the same object on every call.
func TestManagersRacingToPublishAgree(t *testing.T) {
	for range 50 {
		x, _ := concurrencyWorld(t)
		c := x.ClassElement("C").(ClassElementImpl)
		MarkLinked(x.TestLibrary())
		managers := make([]InheritanceManager3, 8)
		first := make([]Interface, len(managers))
		var start, wg sync.WaitGroup
		start.Add(1)
		for i := range managers {
			managers[i] = NewInheritanceManager3()
			wg.Add(1)
			go func() {
				defer wg.Done()
				start.Wait()
				first[i] = managers[i].GetInterface(c)
			}()
		}
		start.Done()
		wg.Wait()
		for i, m := range managers {
			if again := m.GetInterface(c); again != first[i] {
				t.Fatalf("manager %d returned two different interfaces", i)
			}
			if first[i] != first[0] {
				t.Fatalf("manager %d did not take the published interface", i)
			}
		}
	}
}
