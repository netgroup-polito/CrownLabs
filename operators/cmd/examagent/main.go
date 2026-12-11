// Copyright 2020-2026 Politecnico di Torino
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package main contains the entrypoint for the exam agent.
package main

import (
	"fmt"
	"net/http"
	"os"
	"path"
	"time"

	"k8s.io/klog/v2"
	"k8s.io/klog/v2/textlogger"

	"github.com/netgroup-polito/CrownLabs/operators/pkg/examagent"
	"github.com/netgroup-polito/CrownLabs/operators/pkg/utils"
)

func main() {
	examagent.Options.Init()
	log := textlogger.NewLogger(textlogger.NewConfig()).WithName("examagent")

	if err := examagent.Options.Parse(); err != nil {
		log.Error(err, "invalid configuration")
		os.Exit(1)
	}
	if examagent.Options.AllowedIPs == "" {
		klog.Warning("No IP allowlist is configured. Instance API access is unrestricted. Set --allowed-ips in production.")
	}

	k8sClient, err := utils.NewK8sClient()
	if err != nil {
		log.Error(err, "unable to prepare k8s client")
		os.Exit(1)
	}

	var (
		InstanceRoot  = "/instance"
		InstancesRoot = "/instances"
		TemplateRoot  = "/template"
		TemplatesRoot = "/templates"
		InstanceEP    = path.Join(examagent.Options.BasePath, InstanceRoot) + "/"
		InstancesEP   = path.Join(examagent.Options.BasePath, InstancesRoot) + "/"
		TemplateEP    = path.Join(examagent.Options.BasePath, TemplateRoot) + "/"
		TemplatesEP   = path.Join(examagent.Options.BasePath, TemplatesRoot) + "/"
	)

	handler := http.NewServeMux()
	server := &http.Server{
		Addr:              examagent.Options.ListenerAddr,
		Handler:           handler,
		ReadHeaderTimeout: 2 * time.Second, // Required to limit the effects of the Slowloris attack.
	}

	handler.HandleFunc("/healthz", healthzHandler)

	instanceHandler := examagent.NewInstanceHandler(log.WithName("instance"), k8sClient, InstanceRoot)
	handler.HandleFunc(InstanceEP+"{id}/stop", instanceHandler.HandleStop)
	handler.Handle(InstanceEP, instanceHandler)
	handler.Handle(InstancesEP, &examagent.InstanceHandler{Log: log.WithName("instance"), Client: k8sClient, AdapterEndpoint: InstancesRoot})

	handler.Handle(TemplateEP, &examagent.TemplateHandler{Log: log.WithName("template"), Client: k8sClient})
	handler.Handle(TemplatesEP, &examagent.TemplateHandler{Log: log.WithName("template"), Client: k8sClient})

	log.Info("CrownLabs Exam Agent started", "bind", examagent.Options.ListenerAddr)
	log.Error(server.ListenAndServe(), "unable to start http server")
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, "OK")
}
