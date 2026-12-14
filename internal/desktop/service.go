package desktop

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/dinkisstyle/dkst-even-capture/internal/phone"
	"github.com/dinkisstyle/dkst-even-capture/internal/recording"
	"github.com/dinkisstyle/dkst-even-capture/internal/simulator"
	"github.com/dinkisstyle/dkst-even-capture/internal/toolchain"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type Service struct {
	mu      sync.RWMutex
	current *simulator.Session
	bridge  *simulator.Bridge
	phone   *phone.View
	project *toolchain.Process
	packLog *toolchain.Log
	active  *recording.Recording
	pending *recording.Recording
}

func (s *Service) ChooseFolder() (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("Choose an EvenHub plugin folder").
		CanChooseDirectories(true).CanChooseFiles(false).PromptForSingleSelection()
}

func (s *Service) Connect(ctx context.Context, address string) (bool, error) {
	target, err := simulator.AppURL(address)
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	session, bridge, err := s.connectSimulator(ctx)
	if err != nil {
		return false, err
	}
	window, _ := application.Get().Window.GetByName("capture")
	host, ok := window.(*application.WebviewWindow)
	if !ok {
		s.abandonConnection(session)
		return false, fmt.Errorf("the main window is unavailable")
	}
	view, err := phone.New(host, target, bridge.URL)
	if err != nil {
		s.abandonConnection(session)
		return false, err
	}
	s.mu.Lock()
	if s.current != session {
		s.mu.Unlock()
		view.Close()
		return false, fmt.Errorf("the simulator connection was closed")
	}
	s.phone = view
	s.mu.Unlock()
	hidden := hideSimulator(session)
	if hidden {
		host.Focus()
	}
	return hidden, nil
}

func (s *Service) connectSimulator(ctx context.Context) (*simulator.Session, *simulator.Bridge, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active != nil {
		return nil, nil, fmt.Errorf("stop the recording before connecting")
	}
	s.closeSimulator()
	bridge, err := simulator.NewBridge()
	if err != nil {
		return nil, nil, err
	}
	s.bridge = bridge
	session, err := simulator.Launch(ctx, bridge.URL)
	if err != nil {
		s.closeSimulator()
		return nil, nil, err
	}
	s.current = session
	if err := bridge.Wait(ctx); err != nil {
		s.closeSimulator()
		return nil, nil, err
	}
	return session, bridge, nil
}

func (s *Service) abandonConnection(session *simulator.Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current == session {
		s.closeSimulator()
	}
}

func hideSimulator(session *simulator.Session) bool {
	for attempt := 0; attempt < 6; attempt++ {
		for _, pid := range session.ProcessIDs() {
			if phone.HideApplication(pid) {
				return true
			}
		}
		if !session.Running() {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	return false
}

func (s *Service) LayoutPhone(x, y, width, height, cssWidth, cssHeight float64) {
	s.mu.RLock()
	view := s.phone
	s.mu.RUnlock()
	if view != nil {
		view.Layout(x, y, width, height, cssWidth, cssHeight)
	}
}

func (s *Service) LaunchProject(folder string) (string, error) {
	s.mu.Lock()
	if s.active != nil {
		s.mu.Unlock()
		return "", fmt.Errorf("stop the recording before starting a project")
	}
	if s.project != nil {
		s.project.Stop()
		s.project = nil
	}
	project, err := toolchain.LaunchProject(folder)
	if err != nil {
		s.mu.Unlock()
		return "", err
	}
	s.project = project
	s.packLog = nil
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return toolchain.WaitForProjectURL(ctx, project)
}

func (s *Service) InspectProject(folder string) (toolchain.ProjectInfo, error) {
	return toolchain.InspectProject(folder)
}

func (s *Service) PackageProject(ctx context.Context, folder, customVersion string) (toolchain.PackageResult, error) {
	s.mu.Lock()
	if s.active != nil {
		s.mu.Unlock()
		return toolchain.PackageResult{}, fmt.Errorf("stop the recording before packaging")
	}
	log := &toolchain.Log{}
	s.packLog = log
	s.mu.Unlock()
	return toolchain.PackageProject(ctx, folder, customVersion, log)
}

func (s *Service) ProjectLog() string {
	s.mu.RLock()
	project := s.project
	packLog := s.packLog
	s.mu.RUnlock()
	var parts []string
	if project != nil {
		if text := strings.TrimSpace(toolchain.CleanLog(project)); text != "" {
			parts = append(parts, text)
		}
	}
	if packLog != nil {
		if text := strings.TrimSpace(toolchain.CleanLogText(packLog)); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n\n")
}

func (s *Service) Disconnect() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active != nil {
		return fmt.Errorf("stop the recording before disconnecting")
	}
	s.closeSession()
	return nil
}

func (s *Service) closeSimulator() {
	if s.phone != nil {
		s.phone.Close()
		s.phone = nil
	}
	if s.bridge != nil {
		s.bridge.Close()
		s.bridge = nil
	}
	if s.current != nil {
		s.current.Close()
		s.current = nil
	}
}

func (s *Service) closeSession() {
	s.closeSimulator()
	if s.project != nil {
		s.project.Stop()
		s.project = nil
	}
	s.packLog = nil
}

func (s *Service) session() (*simulator.Session, error) {
	s.mu.RLock()
	session := s.current
	s.mu.RUnlock()
	if session == nil || !session.Running() {
		return nil, fmt.Errorf("the simulator is disconnected")
	}
	return session, nil
}

func (s *Service) Frame(ctx context.Context) (string, error) {
	session, err := s.session()
	if err != nil {
		return "", err
	}
	png, err := session.Frame(ctx)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(png), nil
}

func (s *Service) SaveStill(ctx context.Context) (string, error) {
	session, err := s.session()
	if err != nil {
		return "", err
	}
	frameCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	png, err := session.Frame(frameCtx)
	cancel()
	if err != nil {
		return "", fmt.Errorf("capture glasses frame: %w", err)
	}
	path, err := application.Get().Dialog.SaveFile().
		SetMessage("Save transparent PNG").
		CanCreateDirectories(true).
		SetFilename("DKST Even Capture "+time.Now().Format("2006-01-02 15-04-05")+".png").
		AddFilter("PNG Image", "*.png").PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(path), ".png") {
		return "", fmt.Errorf("choose a filename ending in .png")
	}
	output, err := os.CreateTemp(filepath.Dir(path), ".dkst-even-capture-*.png")
	if err != nil {
		return "", fmt.Errorf("save still: %w", err)
	}
	defer os.Remove(output.Name())
	_, writeErr := output.Write(png)
	closeErr := output.Close()
	if writeErr != nil {
		return "", fmt.Errorf("save still: %w", writeErr)
	}
	if closeErr != nil {
		return "", fmt.Errorf("save still: %w", closeErr)
	}
	if err := os.Rename(output.Name(), path); err != nil {
		return "", fmt.Errorf("save still: %w", err)
	}
	return path, nil
}

func (s *Service) Input(ctx context.Context, action string) error {
	session, err := s.session()
	if err != nil {
		return err
	}
	return session.Input(ctx, action)
}

func (s *Service) StartRecording() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active != nil || s.pending != nil {
		return fmt.Errorf("save or discard the previous recording first")
	}
	session := s.current
	if session == nil || !session.Running() {
		return fmt.Errorf("connect the simulator first")
	}
	rec, err := recording.Start(func(ctx context.Context) ([]byte, error) {
		return session.Frame(ctx)
	})
	if err == nil {
		s.active = rec
	}
	return err
}

func (s *Service) RecordingFinished() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.active != nil && s.active.Finished()
}

func (s *Service) StopRecording() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active == nil {
		return fmt.Errorf("there is no active recording")
	}
	rec := s.active
	err := rec.Finish()
	s.active = nil
	if err != nil {
		rec.Discard()
		return err
	}
	s.pending = rec
	return nil
}

func (s *Service) SaveRecording() (string, error) {
	// The dialog blocks until the user chooses a path. Leave preview calls free to run.
	s.mu.RLock()
	rec := s.pending
	s.mu.RUnlock()
	if rec == nil {
		return "", fmt.Errorf("there is no recording to save")
	}
	path, err := application.Get().Dialog.SaveFile().
		SetMessage("Save as ProRes 4444 with alpha").
		CanCreateDirectories(true).
		SetFilename("DKST Even Capture "+time.Now().Format("2006-01-02 15-04-05")+".mov").
		AddFilter("ProRes 4444 MOV", "*.mov").PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(path), ".mov") {
		return "", fmt.Errorf("choose a filename ending in .mov")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending != rec {
		return "", fmt.Errorf("the recording is no longer available")
	}
	if err := rec.Save(path); err != nil {
		return "", fmt.Errorf("save recording: %w", err)
	}
	rec.Discard()
	s.pending = nil
	return path, nil
}

func (s *Service) DiscardRecording() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending != nil {
		s.pending.Discard()
		s.pending = nil
	}
}

// ServiceShutdown runs when Wails shuts down.
func (s *Service) ServiceShutdown() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active != nil {
		_ = s.active.Finish()
		s.active.Discard()
		s.active = nil
	}
	if s.pending != nil {
		s.pending.Discard()
		s.pending = nil
	}
	s.closeSession()
	return nil
}
