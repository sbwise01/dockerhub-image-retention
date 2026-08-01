package cluster

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"github.com/sbwise01/dockerhub-image-retention/internal/image"
)

type InUseTags map[string]map[string]struct{}

func CollectInUseTags(ctx context.Context, configuredRepos map[string]struct{}) (InUseTags, error) {
	cfg, err := rest.InClusterConfig()
	if err != nil {
		return nil, fmt.Errorf("in-cluster config: %w", err)
	}
	clientset, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf("kubernetes client: %w", err)
	}

	inUse := make(InUseTags)
	add := func(rawImage string) {
		repo, tag, ok := image.ParseTaggedReference(rawImage)
		if !ok {
			return
		}
		if _, ok := configuredRepos[repo]; !ok {
			return
		}
		if inUse[repo] == nil {
			inUse[repo] = map[string]struct{}{}
		}
		inUse[repo][tag] = struct{}{}
	}

	namespaces, err := clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list namespaces: %w", err)
	}
	for _, ns := range namespaces.Items {
		if err := collectNamespace(ctx, clientset, ns.Name, add); err != nil {
			return nil, err
		}
	}
	return inUse, nil
}

func collectNamespace(ctx context.Context, clientset kubernetes.Interface, namespace string, add func(string)) error {
	pods, err := clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("list pods in %q: %w", namespace, err)
	}
	for _, pod := range pods.Items {
		collectPodSpec(&pod.Spec, add)
	}

	deployments, err := clientset.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("list deployments in %q: %w", namespace, err)
	}
	for _, item := range deployments.Items {
		collectPodSpec(&item.Spec.Template.Spec, add)
	}

	statefulSets, err := clientset.AppsV1().StatefulSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("list statefulsets in %q: %w", namespace, err)
	}
	for _, item := range statefulSets.Items {
		collectPodSpec(&item.Spec.Template.Spec, add)
	}

	daemonSets, err := clientset.AppsV1().DaemonSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("list daemonsets in %q: %w", namespace, err)
	}
	for _, item := range daemonSets.Items {
		collectPodSpec(&item.Spec.Template.Spec, add)
	}

	replicaSets, err := clientset.AppsV1().ReplicaSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("list replicasets in %q: %w", namespace, err)
	}
	for _, item := range replicaSets.Items {
		collectPodSpec(&item.Spec.Template.Spec, add)
	}

	jobs, err := clientset.BatchV1().Jobs(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("list jobs in %q: %w", namespace, err)
	}
	for _, item := range jobs.Items {
		collectPodSpec(&item.Spec.Template.Spec, add)
	}

	cronJobs, err := clientset.BatchV1().CronJobs(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("list cronjobs in %q: %w", namespace, err)
	}
	for _, item := range cronJobs.Items {
		collectPodSpec(&item.Spec.JobTemplate.Spec.Template.Spec, add)
	}
	return nil
}

func collectPodSpec(spec *corev1.PodSpec, add func(string)) {
	if spec == nil {
		return
	}
	for _, container := range spec.InitContainers {
		add(container.Image)
	}
	for _, container := range spec.Containers {
		add(container.Image)
	}
}
