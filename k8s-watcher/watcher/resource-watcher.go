package watcher

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
)

type informerFunc func(f informers.SharedInformerFactory) cache.SharedIndexInformer

var supported = map[string]informerFunc{
	"pods": func(f informers.SharedInformerFactory) cache.SharedIndexInformer {
		return f.Core().V1().Pods().Informer()
	},
	"services": func(f informers.SharedInformerFactory) cache.SharedIndexInformer {
		return f.Core().V1().Services().Informer()
	},
	"secrets": func(f informers.SharedInformerFactory) cache.SharedIndexInformer {
		return f.Core().V1().Secrets().Informer()
	},
	"configmaps": func(f informers.SharedInformerFactory) cache.SharedIndexInformer {
		return f.Core().V1().ConfigMaps().Informer()
	},
	"deployments": func(f informers.SharedInformerFactory) cache.SharedIndexInformer {
		return f.Apps().V1().Deployments().Informer()
	},
	"statefulsets": func(f informers.SharedInformerFactory) cache.SharedIndexInformer {
		return f.Apps().V1().StatefulSets().Informer()
	},
}

// WatchResources starts one informer per (namespace, resource) and logs add/delete events.
// Existing objects are reported as "added" during the initial list.
func WatchResources(ctx context.Context, clientset *kubernetes.Clientset, namespaces, resources []string) {
	if clientset == nil {
		log.Fatal("kube clientset is null..")
	}

	for _, ns := range namespaces {
		go watchNamespace(ctx, clientset, ns, resources)
	}
}

func watchNamespace(ctx context.Context, clientset *kubernetes.Clientset, namespace string, resources []string) {
	factory := informers.NewSharedInformerFactoryWithOptions(clientset, time.Minute, informers.WithNamespace(namespace))

	var synced []cache.InformerSynced
	for _, res := range resources {
		res = strings.ToLower(res)
		build, ok := supported[res]
		if !ok {
			log.Printf("unsupported resource %q, skipping", res)
			continue
		}

		kind := res
		informer := build(factory)
		_, err := informer.AddEventHandler(cache.ResourceEventHandlerFuncs{
			AddFunc: func(obj interface{}) {
				if o, ok := obj.(metav1.Object); ok {
					fmt.Printf("[+] %s added in %s: %s\n", kind, namespace, o.GetName())
				}
			},
			DeleteFunc: func(obj interface{}) {
				if t, ok := obj.(cache.DeletedFinalStateUnknown); ok {
					obj = t.Obj
				}
				if o, ok := obj.(metav1.Object); ok {
					fmt.Printf("[-] %s deleted from %s: %s\n", kind, namespace, o.GetName())
				}
			},
		})
		if err != nil {
			log.Printf("failed to add handler for %s in %s: %v", res, namespace, err)
			continue
		}
		synced = append(synced, informer.HasSynced)
	}

	factory.Start(ctx.Done())

	if !cache.WaitForCacheSync(ctx.Done(), synced...) {
		log.Printf("Cache sync aborted for namespace: %s\n", namespace)
		return
	}
	log.Printf("Cache synced for namespace: %s. Ready to watch events.\n", namespace)

	<-ctx.Done()
	log.Printf("Stopped watching namespace: %s\n", namespace)
}
