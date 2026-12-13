package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/nrshafi/nanoclick-go/internal/macro"
)

// MacroService exposes macro library CRUD, recording, playback, and step-debugging to Wails v3.
type MacroService struct {
	rt *AppRuntime
}

// NewMacroService creates a MacroService backed by rt.
func NewMacroService(rt *AppRuntime) *MacroService {
	return &MacroService{rt: rt}
}

// ListMacros returns all saved macros.
func (s *MacroService) ListMacros() []macro.Macro {
	s.rt.mu.RLock()
	defer s.rt.mu.RUnlock()
	out := make([]macro.Macro, len(s.rt.macros))
	for i, m := range s.rt.macros {
		out[i] = cloneMacro(m)
	}
	return out
}

// GetMacro returns a single macro by ID, or nil if not found.
func (s *MacroService) GetMacro(id string) *macro.Macro {
	m, ok := s.rt.resolveMacro(id)
	if !ok {
		return nil
	}
	return m
}

// SaveMacro validates and upserts a macro in the library and persists macros.json.
func (s *MacroService) SaveMacro(m macro.Macro) (macro.Macro, error) {
	now := time.Now().UnixMilli()
	if strings.TrimSpace(m.ID) == "" {
		m.ID = fmt.Sprintf("macro_%d_%d", now, s.rt.macroSeq.Add(1))
	}
	if strings.TrimSpace(m.Name) == "" {
		m.Name = "Untitled Macro"
	}
	if strings.TrimSpace(m.Icon) == "" {
		m.Icon = "layers"
	}
	if m.Actions == nil {
		m.Actions = []macro.Action{}
	}
	if m.Repeat.Mode == "" {
		m.Repeat = macro.RepeatOnce()
	}
	if m.CreatedAt == 0 {
		m.CreatedAt = now
	}
	m.UpdatedAt = now

	if err := m.Validate(); err != nil {
		return macro.Macro{}, err
	}

	s.rt.mu.Lock()
	found := false
	for i := range s.rt.macros {
		if s.rt.macros[i].ID == m.ID {
			s.rt.macros[i] = cloneMacro(m)
			found = true
			break
		}
	}
	if !found {
		s.rt.macros = append(s.rt.macros, cloneMacro(m))
	}
	macrosCopy := make([]macro.Macro, len(s.rt.macros))
	copy(macrosCopy, s.rt.macros)
	s.rt.mu.Unlock()

	if err := s.rt.persistMacros(macrosCopy); err != nil {
		return macro.Macro{}, err
	}
	return cloneMacro(m), nil
}

// DeleteMacro removes a macro by ID and persists macros.json.
func (s *MacroService) DeleteMacro(id string) error {
	s.rt.mu.Lock()
	idx := -1
	for i := range s.rt.macros {
		if s.rt.macros[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		s.rt.mu.Unlock()
		return fmt.Errorf("macro not found: %s", id)
	}
	s.rt.macros = append(s.rt.macros[:idx], s.rt.macros[idx+1:]...)
	macrosCopy := make([]macro.Macro, len(s.rt.macros))
	copy(macrosCopy, s.rt.macros)
	s.rt.mu.Unlock()

	return s.rt.persistMacros(macrosCopy)
}

// DuplicateMacro creates a persisted copy of an existing macro.
func (s *MacroService) DuplicateMacro(id string) (macro.Macro, error) {
	src, ok := s.rt.resolveMacro(id)
	if !ok {
		return macro.Macro{}, fmt.Errorf("macro not found: %s", id)
	}
	now := time.Now().UnixMilli()
	dup := cloneMacro(*src)
	dup.ID = fmt.Sprintf("macro_%d_%d", now, s.rt.macroSeq.Add(1))
	dup.Name = src.Name + " (Copy)"
	dup.CreatedAt = now
	dup.UpdatedAt = now
	return s.SaveMacro(dup)
}

// StartRecording starts capturing raw OS input events into a new macro.
func (s *MacroService) StartRecording(smartDragCompression bool) (MacroRuntimeStatus, error) {
	if err := s.rt.Recorder.Start(smartDragCompression); err != nil {
		return s.GetPlaybackStatus(), err
	}

	s.rt.mu.Lock()
	s.rt.macroStatus = MacroRuntimeStatus{
		State:                "recording",
		ActiveMacroID:        nil,
		ActiveStepIndex:      nil,
		Iteration:            0,
		RecordedSteps:        0,
		SmartDragCompression: smartDragCompression,
	}
	st := s.rt.macroStatus
	s.rt.mu.Unlock()

	s.rt.AddDiagnostic("macro", "Started macro recording", 0, 0)
	s.rt.Emit(EventMacroStatus, st)
	return st, nil
}

// StopRecording finishes recording, normalizes events into a Macro, saves it, and emits macro:recorded.
func (s *MacroService) StopRecording() (macro.Macro, error) {
	recorded, err := s.rt.Recorder.Stop()
	if err != nil {
		return macro.Macro{}, err
	}

	s.rt.mu.RLock()
	count := len(s.rt.macros) + 1
	s.rt.mu.RUnlock()
	recorded.Name = fmt.Sprintf("Recorded Macro %d", count)

	saved, saveErr := s.SaveMacro(recorded)
	if saveErr != nil {
		return macro.Macro{}, saveErr
	}

	s.rt.mu.Lock()
	s.rt.macroStatus.State = "idle"
	s.rt.macroStatus.RecordedSteps = 0
	st := s.rt.macroStatus
	s.rt.mu.Unlock()

	s.rt.AddDiagnostic("macro", fmt.Sprintf("Recorded macro %q (%d steps)", saved.Name, len(saved.Actions)), 0, 0)
	s.rt.Emit(EventMacroStatus, st)
	s.rt.Emit(EventMacroRecorded, saved)
	return saved, nil
}

// Play starts asynchronous macro playback from step 0.
func (s *MacroService) Play(id string) (MacroRuntimeStatus, error) {
	return s.PlayFromStep(id, 0)
}

// PlayFromStep starts asynchronous macro playback from stepIndex.
func (s *MacroService) PlayFromStep(id string, stepIndex int) (MacroRuntimeStatus, error) {
	target, ok := s.rt.resolveMacro(id)
	if !ok {
		return s.GetPlaybackStatus(), fmt.Errorf("macro not found: %s", id)
	}

	s.rt.mu.Lock()
	s.rt.emergencyStopped = false
	s.rt.activeMacroID = target.ID
	s.rt.activeMacroName = target.Name
	s.rt.mu.Unlock()

	if err := s.rt.Executor.PlayFromAsync(*target, stepIndex); err != nil {
		s.rt.mu.Lock()
		s.rt.activeMacroID = ""
		s.rt.activeMacroName = ""
		s.rt.mu.Unlock()
		s.rt.AddDiagnostic("guard", fmt.Sprintf("Macro play blocked: %v", err), 0, 0)
		return s.GetPlaybackStatus(), err
	}

	step := stepIndex
	macroID := target.ID
	s.rt.mu.Lock()
	s.rt.macroStatus.State = "playing"
	s.rt.macroStatus.ActiveMacroID = &macroID
	s.rt.macroStatus.ActiveStepIndex = &step
	s.rt.macroStatus.Iteration = 1
	st := s.rt.macroStatus
	s.rt.mu.Unlock()

	s.rt.AddDiagnostic("macro", fmt.Sprintf("Playing macro %q from step %d", target.Name, stepIndex), 0, 0)
	s.rt.Emit(EventMacroStatus, st)
	s.rt.Emit(EventClickerStatus, s.rt.EngineStatus())
	return st, nil
}

// StepNext executes a single step of the given macro for step-debugging.
func (s *MacroService) StepNext(id string) (MacroRuntimeStatus, error) {
	target, ok := s.rt.resolveMacro(id)
	if !ok {
		return s.GetPlaybackStatus(), fmt.Errorf("macro not found: %s", id)
	}

	s.rt.mu.Lock()
	if s.rt.activeMacroID != id {
		s.rt.Executor.Rewind()
		s.rt.activeMacroID = target.ID
		s.rt.activeMacroName = target.Name
	}
	s.rt.mu.Unlock()

	stepped, err := s.rt.Executor.Step(*target)
	if err != nil {
		return s.GetPlaybackStatus(), err
	}

	curStep := s.rt.Executor.CurrentStep()
	macroID := target.ID
	s.rt.mu.Lock()
	if stepped {
		s.rt.macroStatus.State = "paused"
		s.rt.macroStatus.ActiveMacroID = &macroID
		s.rt.macroStatus.ActiveStepIndex = &curStep
	} else {
		s.rt.macroStatus.State = "idle"
		s.rt.macroStatus.ActiveMacroID = nil
		s.rt.macroStatus.ActiveStepIndex = nil
	}
	st := s.rt.macroStatus
	s.rt.mu.Unlock()

	s.rt.Emit(EventMacroStatus, st)
	return st, nil
}

// Rewind resets the step-debugger cursor for id back to step 0.
func (s *MacroService) Rewind(id string) (MacroRuntimeStatus, error) {
	target, ok := s.rt.resolveMacro(id)
	if !ok {
		return s.GetPlaybackStatus(), fmt.Errorf("macro not found: %s", id)
	}

	s.rt.Executor.Rewind()
	zero := 0
	macroID := target.ID

	s.rt.mu.Lock()
	s.rt.activeMacroID = target.ID
	s.rt.activeMacroName = target.Name
	s.rt.macroStatus.State = "paused"
	s.rt.macroStatus.ActiveMacroID = &macroID
	s.rt.macroStatus.ActiveStepIndex = &zero
	s.rt.macroStatus.Iteration = 0
	st := s.rt.macroStatus
	s.rt.mu.Unlock()

	s.rt.Emit(EventMacroStatus, st)
	return st, nil
}

// Stop halts any active macro playback or recording and returns idle status.
func (s *MacroService) Stop() MacroRuntimeStatus {
	if s.rt.Recorder.IsRecording() {
		s.rt.Recorder.Cancel()
	}
	s.rt.Executor.Stop()

	s.rt.mu.Lock()
	s.rt.activeMacroID = ""
	s.rt.activeMacroName = ""
	s.rt.macroStatus.State = "idle"
	s.rt.macroStatus.ActiveMacroID = nil
	s.rt.macroStatus.ActiveStepIndex = nil
	s.rt.macroStatus.RecordedSteps = 0
	st := s.rt.macroStatus
	s.rt.mu.Unlock()

	s.rt.AddDiagnostic("macro", "Macro playback stopped", 0, 0)
	s.rt.Emit(EventMacroStatus, st)
	s.rt.Emit(EventClickerStatus, s.rt.EngineStatus())
	return st
}

// GetPlaybackStatus returns the current MacroRuntimeStatus snapshot.
func (s *MacroService) GetPlaybackStatus() MacroRuntimeStatus {
	s.rt.mu.RLock()
	defer s.rt.mu.RUnlock()
	return s.rt.macroStatus
}
