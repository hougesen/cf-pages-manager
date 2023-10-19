package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type CloudflareAccountsResponse struct {
	Result     []CloudflareAccountsResponseResult   `json:"result"`
	ResultInfo CloudflareAccountsResponseResultInfo `json:"result_info"`
	Success    bool                                 `json:"success"`
	Errors     []any                                `json:"errors"`
	Messages   []any                                `json:"messages"`
}

type CloudflareAccountsResponseSettings struct {
	EnforceTwofactor            bool   `json:"enforce_twofactor"`
	APIAccessEnabled            any    `json:"api_access_enabled"`
	AccessApprovalExpiry        any    `json:"access_approval_expiry"`
	UseAccountCustomNsByDefault bool   `json:"use_account_custom_ns_by_default"`
	DefaultNameservers          string `json:"default_nameservers"`
}

type CloudflareAccountsResponseEnterpriseZoneQuota struct {
	Maximum   int `json:"maximum"`
	Current   int `json:"current"`
	Available int `json:"available"`
}

type CloudflareAccountsResponseLegacyFlags struct {
	EnterpriseZoneQuota CloudflareAccountsResponseEnterpriseZoneQuota `json:"enterprise_zone_quota"`
}

type CloudflareAccountsResponseResult struct {
	ID          string                                `json:"id"`
	Name        string                                `json:"name"`
	Type        string                                `json:"type"`
	Settings    CloudflareAccountsResponseSettings    `json:"settings"`
	LegacyFlags CloudflareAccountsResponseLegacyFlags `json:"legacy_flags"`
	CreatedOn   time.Time                             `json:"created_on"`
}

type CloudflareAccountsResponseResultInfo struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	TotalPages int `json:"total_pages"`
	Count      int `json:"count"`
	TotalCount int `json:"total_count"`
}

func getCloudflareAccounts(apiKey string, page uint) (CloudflareAccountsResponse, error) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts?per_page=50&page=%d", page)

	req, err := http.NewRequest("GET", url, nil)

	var acc CloudflareAccountsResponse

	if err != nil {
		return acc, err
	}

	if err != nil {
		return acc, err
	}

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return acc, err
	}

	defer res.Body.Close()

	bodyBytes, err := io.ReadAll(res.Body)

	if err != nil {
		return acc, err
	}

	decodeErr := json.Unmarshal(bodyBytes, &acc)

	if decodeErr != nil {
		return acc, decodeErr
	}

	return acc, nil
}

type CloudflarePagesProjectResponse struct {
	Result []struct {
		ID        string   `json:"id"`
		Name      string   `json:"name"`
		Subdomain string   `json:"subdomain"`
		Domains   []string `json:"domains"`
		Source    struct {
			Type   string `json:"type"`
			Config struct {
				Owner                        string   `json:"owner"`
				RepoName                     string   `json:"repo_name"`
				ProductionBranch             string   `json:"production_branch"`
				PrCommentsEnabled            bool     `json:"pr_comments_enabled"`
				DeploymentsEnabled           bool     `json:"deployments_enabled"`
				ProductionDeploymentsEnabled bool     `json:"production_deployments_enabled"`
				PreviewDeploymentSetting     string   `json:"preview_deployment_setting"`
				PreviewBranchIncludes        []string `json:"preview_branch_includes"`
				PreviewBranchExcludes        []any    `json:"preview_branch_excludes"`
			} `json:"config"`
		} `json:"source"`
		BuildConfig struct {
			BuildCommand      string `json:"build_command"`
			DestinationDir    string `json:"destination_dir"`
			RootDir           string `json:"root_dir"`
			WebAnalyticsTag   any    `json:"web_analytics_tag"`
			WebAnalyticsToken any    `json:"web_analytics_token"`
		} `json:"build_config,omitempty"`
		DeploymentConfigs struct {
			Preview struct {
				EnvVars                          any    `json:"env_vars"`
				FailOpen                         bool   `json:"fail_open"`
				AlwaysUseLatestCompatibilityDate bool   `json:"always_use_latest_compatibility_date"`
				CompatibilityDate                string `json:"compatibility_date"`
				CompatibilityFlags               []any  `json:"compatibility_flags"`
				BuildImageMajorVersion           int    `json:"build_image_major_version"`
				UsageModel                       string `json:"usage_model"`
			} `json:"preview"`
			Production struct {
				EnvVars                          any    `json:"env_vars"`
				FailOpen                         bool   `json:"fail_open"`
				AlwaysUseLatestCompatibilityDate bool   `json:"always_use_latest_compatibility_date"`
				CompatibilityDate                string `json:"compatibility_date"`
				CompatibilityFlags               []any  `json:"compatibility_flags"`
				BuildImageMajorVersion           int    `json:"build_image_major_version"`
				UsageModel                       string `json:"usage_model"`
			} `json:"production"`
		} `json:"deployment_configs"`
		LatestDeployment struct {
			ID          string    `json:"id"`
			ShortID     string    `json:"short_id"`
			ProjectID   string    `json:"project_id"`
			ProjectName string    `json:"project_name"`
			Environment string    `json:"environment"`
			URL         string    `json:"url"`
			CreatedOn   time.Time `json:"created_on"`
			ModifiedOn  time.Time `json:"modified_on"`
			LatestStage struct {
				Name      string    `json:"name"`
				StartedOn time.Time `json:"started_on"`
				EndedOn   time.Time `json:"ended_on"`
				Status    string    `json:"status"`
			} `json:"latest_stage"`
			DeploymentTrigger struct {
				Type     string `json:"type"`
				Metadata struct {
					Branch        string `json:"branch"`
					CommitHash    string `json:"commit_hash"`
					CommitMessage string `json:"commit_message"`
					CommitDirty   bool   `json:"commit_dirty"`
				} `json:"metadata"`
			} `json:"deployment_trigger"`
			Stages []struct {
				Name      string    `json:"name"`
				StartedOn time.Time `json:"started_on"`
				EndedOn   time.Time `json:"ended_on"`
				Status    string    `json:"status"`
			} `json:"stages"`
			BuildConfig struct {
				BuildCommand      string `json:"build_command"`
				DestinationDir    string `json:"destination_dir"`
				BuildCaching      any    `json:"build_caching"`
				RootDir           string `json:"root_dir"`
				WebAnalyticsTag   any    `json:"web_analytics_tag"`
				WebAnalyticsToken any    `json:"web_analytics_token"`
			} `json:"build_config"`
			Source struct {
				Type   string `json:"type"`
				Config struct {
					Owner             string `json:"owner"`
					RepoName          string `json:"repo_name"`
					ProductionBranch  string `json:"production_branch"`
					PrCommentsEnabled bool   `json:"pr_comments_enabled"`
				} `json:"config"`
			} `json:"source"`
			EnvVars struct {
			} `json:"env_vars"`
			CompatibilityDate      string   `json:"compatibility_date"`
			CompatibilityFlags     []any    `json:"compatibility_flags"`
			BuildImageMajorVersion int      `json:"build_image_major_version"`
			UsageModel             any      `json:"usage_model"`
			Aliases                []string `json:"aliases"`
			IsSkipped              bool     `json:"is_skipped"`
			ProductionBranch       string   `json:"production_branch"`
		} `json:"latest_deployment"`
		CanonicalDeployment struct {
			ID          string    `json:"id"`
			ShortID     string    `json:"short_id"`
			ProjectID   string    `json:"project_id"`
			ProjectName string    `json:"project_name"`
			Environment string    `json:"environment"`
			URL         string    `json:"url"`
			CreatedOn   time.Time `json:"created_on"`
			ModifiedOn  time.Time `json:"modified_on"`
			LatestStage struct {
				Name      string    `json:"name"`
				StartedOn time.Time `json:"started_on"`
				EndedOn   time.Time `json:"ended_on"`
				Status    string    `json:"status"`
			} `json:"latest_stage"`
			DeploymentTrigger struct {
				Type     string `json:"type"`
				Metadata struct {
					Branch        string `json:"branch"`
					CommitHash    string `json:"commit_hash"`
					CommitMessage string `json:"commit_message"`
					CommitDirty   bool   `json:"commit_dirty"`
				} `json:"metadata"`
			} `json:"deployment_trigger"`
			Stages []struct {
				Name      string    `json:"name"`
				StartedOn time.Time `json:"started_on"`
				EndedOn   time.Time `json:"ended_on"`
				Status    string    `json:"status"`
			} `json:"stages"`
			BuildConfig struct {
				BuildCommand      string `json:"build_command"`
				DestinationDir    string `json:"destination_dir"`
				BuildCaching      any    `json:"build_caching"`
				RootDir           string `json:"root_dir"`
				WebAnalyticsTag   any    `json:"web_analytics_tag"`
				WebAnalyticsToken any    `json:"web_analytics_token"`
			} `json:"build_config"`
			Source struct {
				Type   string `json:"type"`
				Config struct {
					Owner             string `json:"owner"`
					RepoName          string `json:"repo_name"`
					ProductionBranch  string `json:"production_branch"`
					PrCommentsEnabled bool   `json:"pr_comments_enabled"`
				} `json:"config"`
			} `json:"source"`
			EnvVars struct {
			} `json:"env_vars"`
			CompatibilityDate      string   `json:"compatibility_date"`
			CompatibilityFlags     []any    `json:"compatibility_flags"`
			BuildImageMajorVersion int      `json:"build_image_major_version"`
			UsageModel             any      `json:"usage_model"`
			Aliases                []string `json:"aliases"`
			IsSkipped              bool     `json:"is_skipped"`
			ProductionBranch       string   `json:"production_branch"`
		} `json:"canonical_deployment"`
		CreatedOn            time.Time `json:"created_on"`
		ProductionBranch     string    `json:"production_branch"`
		ProductionScriptName string    `json:"production_script_name"`
		PreviewScriptName    string    `json:"preview_script_name"`
		BuildConfig0         struct {
			BuildCommand      string `json:"build_command"`
			DestinationDir    string `json:"destination_dir"`
			BuildCaching      bool   `json:"build_caching"`
			RootDir           string `json:"root_dir"`
			WebAnalyticsTag   string `json:"web_analytics_tag"`
			WebAnalyticsToken string `json:"web_analytics_token"`
		} `json:"build_config,omitempty"`
		BuildConfig1 struct {
			BuildCommand      string `json:"build_command"`
			DestinationDir    string `json:"destination_dir"`
			BuildCaching      bool   `json:"build_caching"`
			RootDir           string `json:"root_dir"`
			WebAnalyticsTag   string `json:"web_analytics_tag"`
			WebAnalyticsToken string `json:"web_analytics_token"`
		} `json:"build_config,omitempty"`
	} `json:"result"`
	Success    bool  `json:"success"`
	Errors     []any `json:"errors"`
	Messages   []any `json:"messages"`
	ResultInfo struct {
		Page       int `json:"page"`
		PerPage    int `json:"per_page"`
		Count      int `json:"count"`
		TotalCount int `json:"total_count"`
		TotalPages int `json:"total_pages"`
	} `json:"result_info"`
}

func getPageProjects(apiKey string, accountIdentifier string, page uint) (CloudflarePagesProjectResponse, error) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/pages/projects?page=%d", accountIdentifier, page)

	req, err := http.NewRequest("GET", url, nil)

	var parsedResponse CloudflarePagesProjectResponse

	if err != nil {
		return parsedResponse, err
	}

	if err != nil {
		return parsedResponse, err
	}

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return parsedResponse, err
	}

	defer res.Body.Close()

	bodyBytes, err := io.ReadAll(res.Body)

	if err != nil {
		return parsedResponse, err
	}

	decodeErr := json.Unmarshal(bodyBytes, &parsedResponse)

	if decodeErr != nil {
		return parsedResponse, decodeErr
	}

	return parsedResponse, nil
}

type CloudflarePageDeployments struct {
	Errors   []any `json:"errors"`
	Messages []any `json:"messages"`
	Result   []struct {
		Aliases           []string  `json:"aliases"`
		BuildConfig       any       `json:"build_config"`
		CreatedOn         time.Time `json:"created_on"`
		DeploymentTrigger struct {
			Metadata struct {
				Branch        string `json:"branch"`
				CommitHash    string `json:"commit_hash"`
				CommitMessage string `json:"commit_message"`
			} `json:"metadata"`
			Type string `json:"type"`
		} `json:"deployment_trigger"`
		EnvVars struct {
			BuildVersion struct {
				Value string `json:"value"`
			} `json:"BUILD_VERSION"`
			Env struct {
				Value string `json:"value"`
			} `json:"ENV"`
		} `json:"env_vars"`
		Environment string `json:"environment"`
		ID          string `json:"id"`
		IsSkipped   bool   `json:"is_skipped"`
		LatestStage any    `json:"latest_stage"`
		ModifiedOn  string `json:"modified_on"`
		ProjectID   string `json:"project_id"`
		ProjectName string `json:"project_name"`
		ShortID     string `json:"short_id"`
		Source      any    `json:"source"`
		Stages      []struct {
			EndedOn   time.Time `json:"ended_on"`
			Name      string    `json:"name"`
			StartedOn time.Time `json:"started_on"`
			Status    string    `json:"status"`
		} `json:"stages"`
		URL string `json:"url"`
	} `json:"result"`
	Success    bool `json:"success"`
	ResultInfo struct {
		Count      int `json:"count"`
		Page       int `json:"page"`
		PerPage    int `json:"per_page"`
		TotalCount int `json:"total_count"`
	} `json:"result_info"`
}

func getPageDeployments(apiKey string, accountIdentifier string, projectName string, page uint) (CloudflarePageDeployments, error) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/pages/projects/%s/deployments?page=%d", accountIdentifier, projectName, page)

	req, err := http.NewRequest("GET", url, nil)

	var parsedResponse CloudflarePageDeployments

	if err != nil {
		return parsedResponse, err
	}

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return parsedResponse, err
	}

	defer res.Body.Close()

	bodyBytes, err := io.ReadAll(res.Body)

	if err != nil {
		return parsedResponse, err
	}

	decodeErr := json.Unmarshal(bodyBytes, &parsedResponse)

	if decodeErr != nil {
		return parsedResponse, decodeErr
	}

	return parsedResponse, nil
}

func deleteDeployment(apiKey string, accountIdentifier string, projectName string, deploymentIdentifier string) (bool, error) {
	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/accounts/%s/pages/projects/%s/deployments/%s", accountIdentifier, projectName, deploymentIdentifier)

	req, err := http.NewRequest("DELETE", url, nil)

	if err != nil {
		return false, err
	}

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return false, err
	}

	return res.StatusCode == 200, nil
}
