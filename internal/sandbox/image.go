package sandbox

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"time"
)

// imageFor picks the image by topic. It changes which programs are installed, never the isolation.
func imageFor(topic string) string {
	if topic == "kubernetes" {
		return KubernetesImage
	}
	return Image
}

// Ready reports whether the image for this topic is on this computer. If not, Prepare downloads it.
func (s *Sandbox) Ready(ctx context.Context, topic string) bool {
	_, err := s.docker.ImageInspect(ctx, imageFor(topic))
	return err == nil
}

// Prepare builds the image for this topic, if start.sh has not. The first time takes minutes. After that
// Docker's cache makes it quick, so it runs once per start of the program to pick up changes.
func (s *Sandbox) Prepare(ctx context.Context, topic string) error {
	if imageFor(topic) == Image {
		return nil
	}
	s.building.Lock()
	defer s.building.Unlock()
	if s.built {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "build", "--quiet", "--tag", KubernetesImage, "images/kubernetes").CombinedOutput()
	if err != nil {
		log.Printf("building %s: %v\n%s", KubernetesImage, err, out)
		if !s.Ready(context.WithoutCancel(ctx), topic) {
			return errors.New("could not download Kubernetes. Check your internet connection and try again. The terminal that runs Mock Outages shows the details")
		}
		fmt.Println("The build failed, so this uses the Kubernetes image from last time.")
	}
	s.built = true
	return nil
}
