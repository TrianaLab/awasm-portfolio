// Package preload seeds the in-memory repository with the portfolio's
// static content. To customize the portfolio, edit the slices below.
package preload

import (
	"time"

	"github.com/TrianaLab/awasm-portfolio/internal/models"
	"github.com/TrianaLab/awasm-portfolio/internal/models/types"
	"github.com/TrianaLab/awasm-portfolio/internal/repository"
)

const (
	namespaceName = "default"
	ownerName     = "eduardo-diaz"
)

// PreloadData populates repo with the namespace, the aggregate Resume,
// and every child resource the resume aggregates.
func PreloadData(repo *repository.InMemoryRepository) {
	now := time.Now()
	owner := models.OwnerReference{Kind: "resume", Name: ownerName, Namespace: namespaceName}
	mk := func(kind, name string) models.Meta {
		return models.Meta{
			Kind:              kind,
			Name:              name,
			Namespace:         namespaceName,
			OwnerRef:          owner,
			CreationTimestamp: now,
		}
	}

	namespace := &types.Namespace{Meta: models.Meta{Kind: "namespace", Name: namespaceName}}
	basics := buildBasics(mk)
	work := buildWork(mk)
	education := buildEducation(mk)
	volunteer := buildVolunteer(mk)
	certificates := buildCertificates(mk)
	skills := buildSkills(mk)
	languages := buildLanguages(mk)
	interests := buildInterests(mk)

	resume := &types.Resume{
		Meta: models.Meta{
			Kind:              "resume",
			Name:              "main-resume",
			Namespace:         namespaceName,
			CreationTimestamp: now,
		},
		Basics:       *basics,
		Work:         work,
		Volunteer:    volunteer,
		Education:    education,
		Certificates: certificates,
		Skills:       skills,
		Languages:    languages,
		Interests:    interests,
	}

	resources := []models.Resource{namespace, resume, basics}
	for i := range work {
		resources = append(resources, &work[i])
	}
	for i := range volunteer {
		resources = append(resources, &volunteer[i])
	}
	for i := range education {
		resources = append(resources, &education[i])
	}
	for i := range certificates {
		resources = append(resources, &certificates[i])
	}
	for i := range skills {
		resources = append(resources, &skills[i])
	}
	for i := range languages {
		resources = append(resources, &languages[i])
	}
	for i := range interests {
		resources = append(resources, &interests[i])
	}

	for _, resource := range resources {
		if _, err := repo.Create(resource); err != nil {
			panic(err)
		}
	}
}

func buildBasics(mk func(kind, name string) models.Meta) *types.Basics {
	return &types.Basics{
		Meta:     mk("basics", "basics-eduardo-diaz"),
		FullName: "Eduardo Díaz",
		Label:    "Platform Engineer",
		Email:    "edudiazasencio@gmail.com",
		Url:      "https://edudiaz.dev",
		Phone:    "+34 622287557",
		Summary:  "The work of mine you can actually read is open source. Most of it sits under TrianaLab: Pacto, which tells you which services a change breaks before it ships and checks what is actually running, Mira, an OTLP-native telemetry storage engine an agent can query over MCP, and Aval, which turns test results into signed OCI artifacts so a heavy test runs once and is reused wherever its inputs match. Alongside them sit awasm-portfolio, the site serving this resume, and remake, a small CLI that ships Makefiles as OCI artifacts. My day job is platform engineering at Emergence AI. The rest goes upstream, in docs and fixes for KEDA, Artifact Hub, container2wasm, CloudTTY, Argo CD, Docker and Spin.",
		Location: types.Location{
			PostalCode:  "41010",
			City:        "Sevilla",
			Region:      "Andalucía",
			CountryCode: "ES",
		},
		Profiles: []types.Profile{
			{Network: "LinkedIn", Username: "eduardo-diaz-asencio", Url: "https://www.linkedin.com/in/eduardo-diaz-asencio/"},
			{Network: "GitHub", Username: "edu-diaz", Url: "https://github.com/edu-diaz"},
		},
	}
}

func buildWork(mk func(kind, name string) models.Meta) []types.Work {
	return []types.Work{
		{
			Meta:      mk("work", "work-staffplat-emergenceai"),
			Company:   "Emergence AI",
			Position:  "Senior Staff Platform Engineer",
			URL:       "https://emergence.ai",
			StartDate: "2026-07-01",
			Summary:   "Platform engineering at Emergence AI, on a wider scope than when I joined. Internal work and still in progress, so there is little I can show publicly.",
		},
		{
			Meta:      mk("work", "work-staffeng-emergenceai"),
			Company:   "Emergence AI",
			Position:  "Staff Platform Engineer",
			URL:       "https://emergence.ai",
			StartDate: "2026-01-01",
			EndDate:   "2026-07-01",
			Summary:   "Platform engineering at Emergence AI, owning a broader slice of the internal platform than in the previous role. Internal work, so there is little I can show publicly.",
		},
		{
			Meta:      mk("work", "work-mlops-emergenceai"),
			Company:   "Emergence AI",
			Position:  "Platform Engineer",
			URL:       "https://emergence.ai",
			StartDate: "2024-07-29",
			EndDate:   "2026-01-01",
			Summary:   "Platform and infrastructure engineering on the systems Emergence AI runs internally. Nothing public to link here.",
		},
		{
			Meta:      mk("work", "work-prodeng-appian"),
			Company:   "Appian Corporation",
			Position:  "Product Software Engineer - Kubernetes Team",
			URL:       "https://appian.com",
			StartDate: "2024-02-01",
			EndDate:   "2024-07-29",
			Summary:   "Worked on the Kubernetes team building services that supported elastic scale and let product teams ship frequent, reliable, high-impact changes. Focused on reducing the friction and toil around data in new product services and features (lifecycle management, retention, analytics, easy-to-use APIs) as part of making Appian more Kubernetes-native across cloud and self-managed deployments.",
		},
		{
			Meta:      mk("work", "work-ssoleng-appian"),
			Company:   "Appian Corporation",
			Position:  "Senior Solution Engineer – Infrastructure Team",
			URL:       "https://appian.com",
			StartDate: "2023-10-01",
			EndDate:   "2024-02-01",
			Summary:   "Resolved the Kubernetes and cloud incidents that escalated past lower tiers: the failures whose root cause spanned observability, networking and automation at once. Translated recurring failure modes into platform-level changes that prevented them at the source rather than re-running the same diagnosis next quarter.",
		},
		{
			Meta:      mk("work", "work-soleng-appian"),
			Company:   "Appian Corporation",
			Position:  "Solution Engineer – Infrastructure Team",
			URL:       "https://appian.com",
			StartDate: "2022-10-01",
			EndDate:   "2023-10-01",
			Summary:   "Supported enterprise customers running Appian on Kubernetes across cloud and on-prem deployments. Owned observability tuning, performance investigations and cluster-level troubleshooting; partnered with product and engineering to harden infrastructure reliability and the delivery path it sat behind.",
		},
		{
			Meta:      mk("work", "work-asoleng-appian"),
			Company:   "Appian Corporation",
			Position:  "Associate Solution Engineer",
			URL:       "https://appian.com",
			StartDate: "2021-11-01",
			EndDate:   "2022-10-01",
			Summary:   "Joined the infrastructure team focused on networking, storage and observability for Appian's self-managed Kubernetes deployments. Built the operational fluency in containerized environments and customer-incident response that the platform work in later roles ran on.",
		},
		{
			Meta:      mk("work", "work-qaeng-solera"),
			Company:   "Solera Holdings",
			Position:  "Software QA Engineer",
			URL:       "https://solera.com",
			StartDate: "2020-08-01",
			EndDate:   "2021-11-01",
			Summary:   "Worked alongside developers and architects to bake testability into applications at design time, defining the tagging, naming and component standards the rest of the team built against. Authored test plans and automated regression suites integrated into the team's CI workflows.",
		},
	}
}

func buildEducation(mk func(kind, name string) models.Meta) []types.Education {
	return []types.Education{
		{
			Meta:        mk("education", "education-miar-viu"),
			Institution: "Universidad Internacional de Valencia",
			URL:         "https://www.universidadviu.com/es/master-inteligencia-artificial",
			Area:        "Artificial Intelligence",
			StudyType:   "M.Eng",
			StartDate:   "2021-09-01",
			EndDate:     "2022-06-30",
			Courses: []string{
				"Python Fundamentals",
				"Mathematics applied to Artificial Intelligence",
				"Optimization Algorithms",
				"Supervised Learning",
				"Fuzzy Reasoning",
				"Unsupervised Learning",
				"Neural Networks and Deep Learning",
				"Reinforcement Learning",
				"Master's Thesis",
			},
		},
		{
			Meta:        mk("education", "education-gitt-us"),
			Institution: "Universidad de Sevilla",
			URL:         "https://etsi.us.es/en/studies-and-qualifications/degrees/degree-in-telecommunications-engineering",
			Area:        "Telecommunications",
			StudyType:   "B.Eng",
			StartDate:   "2016-09-01",
			EndDate:     "2021-06-01",
			Courses: []string{
				"Physics", "Mathematics", "Statistics", "Theory of Circuits",
				"Electronics", "Operating Systems", "Telecommunication Network Management",
				"Software Engineering", "Security", "Traffic Engineering",
				"Advanced Network Architecture", "Database Design",
				"Network Planning and Simulation", "Telematics Projects",
				"Advanced Telematic Services",
			},
		},
	}
}

func buildVolunteer(mk func(kind, name string) models.Meta) []types.Volunteer {
	return []types.Volunteer{
		{
			Meta:         mk("volunteer", "volunteer-trianalab-aval"),
			Organization: "TrianaLab: aval",
			Position:     "Author and maintainer",
			URL:          "https://github.com/TrianaLab/aval",
			StartDate:    "2026-11-05",
			Summary:      "Verifiable test execution reuse. Aval hashes the inputs a test declares into a fingerprint, signs the result and stores it in the team's own OCI registry; a later job with the same fingerprint checks the signature against its trust policy and skips the run. If reuse cannot be proven safe, the test runs. Ships with GitHub Actions and scope generators for Go, Rust, Python, JavaScript, Java and .NET, with no server and no database beside the registry.",
		},
		{
			Meta:         mk("volunteer", "volunteer-trianalab-mira"),
			Organization: "TrianaLab: mira",
			Position:     "Author and maintainer",
			URL:          "https://github.com/TrianaLab/mira",
			StartDate:    "2026-09-08",
			Summary:      "An OTLP-native telemetry storage engine in a single Rust binary. Logs, traces and metrics land as Arrow IPC blocks that keep the OpenTelemetry resource, scope and signal model as their on-disk layout, so a read maps the block and skips the translation step other backends pay on the way in. A query API, an MCP endpoint, a browser UI and a terminal UI run off that one read path, with no cluster, no sidecar and no database beside it.",
		},
		{
			Meta:         mk("volunteer", "volunteer-trianalab-pacto"),
			Organization: "TrianaLab: pacto",
			Position:     "Author and maintainer",
			URL:          "https://github.com/TrianaLab/pacto",
			StartDate:    "2026-03-03",
			Summary:      "Tells you which services a change breaks before it ships, and checks what is actually running. Each service has one YAML contract in the OCI registry the team already runs: who owns it, what it offers, which services it calls and which of their versions it accepts. A CLI diffs contracts and computes the impact of a release on its consumers, a Kubernetes operator and an eBPF agent compare live network behaviour against what each contract declares, and a dashboard shows the fleet. Opt-in delivery (alpha) ships what the contract graph clears.",
		},
		{
			Meta:         mk("volunteer", "volunteer-remake"),
			Organization: "TrianaLab: remake",
			Position:     "Author and maintainer",
			URL:          "https://github.com/TrianaLab/remake",
			StartDate:    "2025-05-23",
			Summary:      "A lightweight CLI that packages and shares Makefiles as OCI artifacts, bringing the same versioning and distribution model OCI gave containers to the build-system glue that lives alongside them.",
		},
		{
			Meta:         mk("volunteer", "volunteer-trianalab-awasmportfolio"),
			Organization: "TrianaLab: awasm-portfolio",
			Position:     "Author and maintainer",
			URL:          "https://edudiaz.dev",
			StartDate:    "2025-01-19",
			Summary:      "A WebAssembly portfolio: my CV compiled to Wasm and exposed through a real kubectl-style CLI that runs entirely in the browser, with runtime PDF generation and ATS-clean output. Started as a sandbox for browser-side Go and turned into the site this resume is being read on.",
		},
		{
			Meta:         mk("volunteer", "volunteer-jesse-chart"),
			Organization: "Jesse",
			Position:     "Open-source contributor",
			URL:          "https://jesse.trade/",
			StartDate:    "2024-12-29",
			Summary:      "Created a Kubernetes Helm chart for the Jesse AI trading bot.",
		},
		{
			Meta:         mk("volunteer", "volunteer-keda-docs"),
			Organization: "Keda",
			Position:     "Open-source contributor",
			URL:          "https://github.com/kedacore/keda-docs/commits/main/?author=edu-diaz",
			StartDate:    "2025-02-06",
			Summary:      "Improved the GCP Pub/Sub scaler documentation for KEDA, the CNCF Kubernetes event-driven autoscaler.",
		},
		{
			Meta:         mk("volunteer", "volunteer-cloudtty-bug"),
			Organization: "CloudTTY",
			Position:     "Open-source contributor",
			URL:          "https://github.com/cloudtty/cloudtty/commits/main/?author=edu-diaz",
			StartDate:    "2024-02-01",
			Summary:      "Fixed a bug in CloudTTY, the CNCF Kubernetes cloud-shell operator.",
		},
		{
			Meta:         mk("volunteer", "volunteer-spin-docs"),
			Organization: "Fermyon",
			Position:     "Open-source contributor",
			URL:          "https://github.com/fermyon/developer/commits/main/?author=edu-diaz",
			StartDate:    "2024-11-27",
			Summary:      "Improved documentation for Spin, Fermyon's developer tool for building WebAssembly microservices and web applications.",
		},
		{
			Meta:         mk("volunteer", "volunteer-container2wasm-feat"),
			Organization: "container2wasm",
			Position:     "Open-source contributor",
			URL:          "https://github.com/container2wasm/container2wasm/commits/main/?author=edu-diaz",
			StartDate:    "2025-03-08",
			Summary:      "Added Apple Silicon build support to container2wasm, a tool that converts container images into WebAssembly so they can run in the browser.",
		},
		{
			Meta:         mk("volunteer", "volunteer-docker-docs"),
			Organization: "Docker",
			Position:     "Open-source contributor",
			URL:          "https://github.com/docker/docs/commits/main/?author=edu-diaz",
			StartDate:    "2025-05-01",
			Summary:      "Improved the Docker Compose OCI artifacts documentation.",
		},
		{
			Meta:         mk("volunteer", "volunteer-artifacthub-mermaid"),
			Organization: "Artifact Hub",
			Position:     "Open-source contributor",
			URL:          "https://github.com/artifacthub/hub/commits/master/?author=edu-diaz",
			StartDate:    "2026-04-13",
			Summary:      "Added Mermaid diagram rendering to package README files in Artifact Hub, a CNCF project for finding, installing and publishing cloud-native packages.",
		},
		{
			Meta:         mk("volunteer", "volunteer-argocd-autherr"),
			Organization: "Argo CD",
			Position:     "Open-source contributor",
			URL:          "https://github.com/argoproj/argo-cd/commits/master/?author=edu-diaz",
			StartDate:    "2026-07-20",
			Summary:      "Clarified a misleading git authentication failure in Argo CD, the CNCF GitOps continuous-delivery tool for Kubernetes. The repo-server now surfaces a real authentication error instead of Git's cryptic \"terminal prompts disabled\" message.",
		},
		{
			Meta:         mk("volunteer", "volunteer-helm-docs"),
			Organization: "Helm",
			Position:     "Open-source contributor",
			URL:          "https://github.com/helm/helm-www/commits/main/?author=edu-diaz",
			StartDate:    "2026-05-25",
			Summary:      "Pointed the YAML Anchors appendix of the Helm Chart Template Guide at library charts, the Helm-native mechanism for reuse across charts, so readers hitting the documented round-trip pitfall get an alternative instead of a dead end. Applied to both the v3 and v4 docs.",
		},
	}
}

func buildCertificates(mk func(kind, name string) models.Meta) []types.Certificate {
	return []types.Certificate{
		{
			Meta:        mk("certificate", "certificate-tlf-cka"),
			Certificate: "CKA: Certified Kubernetes Administrator",
			Date:        "2022-08-26",
			Issuer:      "The Linux Foundation",
			URL:         "https://www.credly.com/badges/f1c5619d-f6a1-4988-8393-5f9a21455736/linked_in_profile",
		},
		{
			Meta:        mk("certificate", "certificate-tlf-cks"),
			Certificate: "CKS: Certified Kubernetes Security Specialist",
			Date:        "2023-10-06",
			Issuer:      "The Linux Foundation",
			URL:         "https://www.credly.com/badges/9e2a89df-4283-4502-9834-7b11b05bb152/linked_in_profile",
		},
		{
			Meta:        mk("certificate", "certificate-confluent-cf"),
			Certificate: "Confluent Fundamentals Accreditation",
			Date:        "2023-04-03",
			Issuer:      "Confluent",
			URL:         "https://www.credential.net/901b00ba-1188-4eb9-9e24-38d2ee067166#acc.61VbzwAd",
		},
	}
}

func buildSkills(mk func(kind, name string) models.Meta) []types.Skill {
	return []types.Skill{
		{
			Meta:     mk("skill", "skill-programming-languages"),
			Skill:    "Programming Languages",
			Level:    "Advanced",
			Keywords: []string{"Go", "Rust", "Python", "Java", "C", "Bash", "WebAssembly (Wasm)"},
		},
		{
			Meta:     mk("skill", "skill-kubernetes-cloud-native"),
			Skill:    "Kubernetes and Cloud-Native",
			Level:    "Expert",
			Keywords: []string{"Kubernetes", "Helm", "Docker", "Operators", "ArgoCD", "Crossplane", "Istio", "Kyverno", "cert-manager"},
		},
		{
			Meta:     mk("skill", "skill-cloud-platforms"),
			Skill:    "Cloud Platforms",
			Level:    "Expert",
			Keywords: []string{"GCP", "AWS", "Cloudflare"},
		},
		{
			Meta:     mk("skill", "skill-infrastructure-cicd"),
			Skill:    "Infrastructure as Code and CI/CD",
			Level:    "Expert",
			Keywords: []string{"Terraform", "Dagger", "GitHub Actions", "Jenkins", "Ansible", "GitOps", "OCI registries"},
		},
		{
			Meta:     mk("skill", "skill-observability"),
			Skill:    "Observability",
			Level:    "Advanced",
			Keywords: []string{"Prometheus", "Grafana", "OpenTelemetry", "eBPF", "Apache Arrow"},
		},
		{
			Meta:     mk("skill", "skill-security-networking"),
			Skill:    "Security and Networking",
			Level:    "Advanced",
			Keywords: []string{"Kubernetes security (CKS)", "Vault", "Secrets management", "Sigstore and supply-chain signing", "Cloud networking", "Network security", "Telecom networking"},
		},
		{
			Meta:     mk("skill", "skill-platform-engineering"),
			Skill:    "Platform Engineering",
			Level:    "Expert",
			Keywords: []string{"Contract-driven deployment", "Golden paths", "Developer experience", "Self-service platforms", "Multi-tenancy"},
		},
	}
}

func buildLanguages(mk func(kind, name string) models.Meta) []types.Language {
	return []types.Language{
		{Meta: mk("language", "language-spanish"), Language: "Spanish", Fluency: "Native"},
		{Meta: mk("language", "language-english"), Language: "English", Fluency: "Advanced - C1"},
		{Meta: mk("language", "language-chinese"), Language: "Mandarin", Fluency: "Basic - HSK2"},
	}
}

func buildInterests(mk func(kind, name string) models.Meta) []types.Interest {
	return []types.Interest{
		{
			Meta:     mk("interest", "interest-open-source"),
			Interest: "Cloud Native",
			Keywords: []string{"Open Source", "Kubernetes", "WebAssembly", "OSDev"},
		},
		{
			Meta:     mk("interest", "interest-mountaineering"),
			Interest: "Mountaineering",
			Keywords: []string{"Mountains", "Hiking", "Trekking"},
		},
		{
			Meta:     mk("interest", "interest-lego-architecture"),
			Interest: "Lego",
			Keywords: []string{"Architecture sets", "Creative builds", "Spatial reasoning"},
		},
		{
			Meta:     mk("interest", "interest-culinary-adventures"),
			Interest: "Gastronomy",
			Keywords: []string{"Cooking", "Mediterranean gastronomy"},
		},
	}
}
