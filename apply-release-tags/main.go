package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	cr "github.com/alibabacloud-go/cr-20181201/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/client"
	"github.com/aliyun/credentials-go/credentials"
)

func main() {
	appConfig, err := getAppConfigFromFlags()
	if err != nil {
		panic(err)
	}

	err = verifyImageReleaseEligibility(appConfig)
	if err != nil {
		panic(err)
	}

	client, err := createCrClient(appConfig)
	if err != nil {
		panic(err)
	}

	allRepos, err := listAllRepos(appConfig, client)
	if err != nil {
		panic(err)
	}

	reposToApplyReleaseTags := filterReposForRelease(appConfig, allRepos)

	imageTagsToBeReleased, err := listImageTagsToBeReleased(appConfig, client, reposToApplyReleaseTags)
	if err != nil {
		panic(err)
	}

	printImageTagsToBeReleased(imageTagsToBeReleased)

	token, err := getRegistryAuthorizationToken(appConfig, client)
	if err != nil {
		panic(err)
	}

	if len(imageTagsToBeReleased) > 0 {
		applyReleaseTags(appConfig, getRegistryUsernameOrDefault(appConfig, os.Getenv("GITHUB_ACTOR")), token, imageTagsToBeReleased)
	}
}

// Pass flag params into program
type AppConfig struct {
	Region               string
	InstanceId           string
	RepoNamespaceName    string
	ContainerRegistryUrl string
	RepoToRelease        string
	gitCommitHash        string
	RegistryUserName     string
	DryRun               bool
}

type ImageTagToBeReleased struct {
	RepoId          string `json:"repoId"`
	RepoName        string `json:"repoName"`
	TagToBeReleased string `json:"tagToBeReleased"`
}

// Set flag params to be inputted from gha
func getAppConfigFromFlags() (AppConfig, error) {
	var appConfig AppConfig

	flag.StringVar(&appConfig.Region, "region", "", "Region")
	flag.StringVar(&appConfig.InstanceId, "instanceId", "", "Instance ID")
	flag.StringVar(&appConfig.RepoNamespaceName, "repoNamespaceName", "", "Repository Namespace Name")
	flag.StringVar(&appConfig.ContainerRegistryUrl, "containerRegistryUrl", "", "Container Registry URL")
	flag.StringVar(&appConfig.RegistryUserName, "registryUserName", "", "Registry User Name")
	flag.StringVar(&appConfig.RepoToRelease, "repoToRelease", "", "Repository to release")
	flag.StringVar(&appConfig.gitCommitHash, "commitHash", "", "Git commit hash to promote based on")
	flag.BoolVar(&appConfig.DryRun, "dryRun", false, "Dry Run")

	flag.Parse()

	if appConfig.Region == "" {
		return AppConfig{}, fmt.Errorf("missing required flag: region")
	}
	if appConfig.InstanceId == "" {
		return AppConfig{}, fmt.Errorf("missing required flag: instanceId")
	}
	if appConfig.RepoNamespaceName == "" {
		return AppConfig{}, fmt.Errorf("missing required flag: repoNamespaceName")
	}
	if appConfig.ContainerRegistryUrl == "" {
		return AppConfig{}, fmt.Errorf("missing required flag: containerRegistryUrl")
	}
	if appConfig.RepoToRelease == "" {
		return AppConfig{}, fmt.Errorf("missing required flag: repoToRelease")
	}

	return appConfig, nil
}

// Initiate container registry client
func createCrClient(appConfig AppConfig) (*cr.Client, error) {
	region := appConfig.Region

	config := new(credentials.Config)

	cred, err := credentials.NewCredential(config)
	if err != nil {
		return nil, err
	}

	client, err := cr.NewClient(&openapi.Config{
		RegionId:   &region,
		Credential: cred,
	})
	return client, err
}

// List all container registry repositories
func listAllRepos(appConfig AppConfig, client *cr.Client) ([]*cr.ListRepositoryResponseBodyRepositories, error) {
	var allRepos []*cr.ListRepositoryResponseBodyRepositories

	instanceId := appConfig.InstanceId
	repoNamespaceName := appConfig.RepoNamespaceName
	repoStatus := "NORMAL"
	pageNo := int32(1)

	listRepoResult, err := client.ListRepository(&cr.ListRepositoryRequest{
		InstanceId:        &instanceId,
		RepoNamespaceName: &repoNamespaceName,
		RepoStatus:        &repoStatus,
		PageNo:            &pageNo,
	})
	if err != nil {
		return allRepos, err
	}

	repos := listRepoResult.Body.Repositories
	allRepos = repos

	for len(repos) > 0 {
		pageNo++
		listRepoResult, err = client.ListRepository(&cr.ListRepositoryRequest{
			InstanceId:        &instanceId,
			RepoNamespaceName: &repoNamespaceName,
			RepoStatus:        &repoStatus,
			PageNo:            &pageNo,
		})
		if err != nil {
			return allRepos, err
		}
		repos = listRepoResult.Body.Repositories
		allRepos = append(allRepos, repos...)
	}

	return allRepos, err
}

func filterReposForRelease(appConfig AppConfig, allRepos []*cr.ListRepositoryResponseBodyRepositories) []*cr.ListRepositoryResponseBodyRepositories {
	if appConfig.RepoToRelease == "all" {
		return allRepos
	}

	var reposToReplicate []*cr.ListRepositoryResponseBodyRepositories
	repoToRelease := appConfig.RepoToRelease

	for _, repo := range allRepos {
		repoName := repo.RepoName
		if *repoName == repoToRelease {
			reposToReplicate = append(reposToReplicate, repo)
		}
	}

	return reposToReplicate
}

// Run through (multiple) check for image eligibility, to be added more in the future for compliance such as attestation
func verifyImageReleaseEligibility(appConfig AppConfig) error {
	// Check to make sure that 'all' for repo names is not used in conjunction with commit hash
	if len(appConfig.gitCommitHash) > 0 && appConfig.RepoToRelease == "all" {
		return fmt.Errorf("Targeted commit deployments can only be used on a single repository. Please specify the repository and commit hash from that repository.")
	}

	return nil
}

func listImageTagsToBeReleased(appConfig AppConfig, client *cr.Client, allRepos []*cr.ListRepositoryResponseBodyRepositories) ([]ImageTagToBeReleased, error) {
	var reposToBeReleased []ImageTagToBeReleased
	var filteredImages []*cr.ListRepoTagResponseBodyImages
	instanceId := appConfig.InstanceId
	targetedCommitDeploy := appConfig.gitCommitHash

	for _, repo := range allRepos {
		repoId := repo.RepoId
		repoName := repo.RepoName

		fmt.Printf("Processing repository: %s (RepoID: %s)\n", *repoName, *repoId)

		// List all container image tags for the container repo
		listRepoTagResult, err := client.ListRepoTag(&cr.ListRepoTagRequest{
			InstanceId: &instanceId,
			RepoId:     repoId,
		})
		if err != nil {
			return reposToBeReleased, err
		}

		images := listRepoTagResult.Body.Images

		// Fetch all image tags in the repositories, then search for commit hash input
		for _, image := range images {
			if len(targetedCommitDeploy) > 0 {
				// feature flag behavior: match commit hash with existing container image tags
				if strings.Contains(*image.Tag, targetedCommitDeploy) {
					filteredImages = append(filteredImages, image)
				}
			} else {
				if !strings.HasPrefix(*image.Tag, "latest") {
					// default behavior: fetch all image tags after :latest
					filteredImages = append(filteredImages, image)
				}
			}
		}

		if len(filteredImages) > 0 {
			for _, image := range filteredImages {
				imageTag := image.Tag

				// Check if the container image has a "release-xxx" prefix
				if strings.HasPrefix(*imageTag, "release") {
					fmt.Printf("Skipping already processed release tag: %s\n", *imageTag)
					continue
				}

				fmt.Printf("Selected image tag to be released: %s\n", *imageTag)

				reposToBeReleased = append(reposToBeReleased, ImageTagToBeReleased{
					RepoId:          *repoId,
					RepoName:        *repoName,
					TagToBeReleased: *imageTag,
				})
			}
		}
	}

	// Check if container images to be released is returned empty
	if len(reposToBeReleased) == 0 {
		return nil, fmt.Errorf("No image found to be released. Please ensure there is an image in the container repository")
	}

	return reposToBeReleased, nil
}

// Get short-lived docker login token for ACR
func getRegistryAuthorizationToken(appConfig AppConfig, client *cr.Client) (string, error) {
	instanceId := appConfig.InstanceId

	GetAuthorizationTokenResult, err := client.GetAuthorizationToken(&cr.GetAuthorizationTokenRequest{
		InstanceId: &instanceId,
	})
	if err != nil {
		return "", fmt.Errorf("GetAuthorizationToken: %w", err)
	}

	return *GetAuthorizationTokenResult.Body.AuthorizationToken, nil
}

func getRegistryUsernameOrDefault(appConfig AppConfig, defaultRegistryUsername string) string {
	if appConfig.RegistryUserName != "" {
		return appConfig.RegistryUserName
	}
	return defaultRegistryUsername
}

// Logging inputs func
func printImageTagsToBeReleased(imageTagsToBeReleased []ImageTagToBeReleased) {
	fmt.Println("Image tags to be released:")

	for _, repo := range imageTagsToBeReleased {
		fmt.Printf("%s:%s\n", repo.RepoName, repo.TagToBeReleased)
	}
}

// Declare new container image name with prefix `release-*`, then docker pull, tag, push
func applyReleaseTags(appConfig AppConfig, registryUsername string, registryPassword string, reposToBeReleased []ImageTagToBeReleased) error {
	containerRegistryUrl := appConfig.ContainerRegistryUrl
	containerRegistryNamespace := appConfig.RepoNamespaceName
	dryRun := appConfig.DryRun

	fmt.Printf("Logging in to %s...\n", containerRegistryUrl)
	err := dockerLogin(containerRegistryUrl, registryUsername, registryPassword, dryRun)
	if err != nil {
		return err
	}

	for _, repo := range reposToBeReleased {
		imageName := fmt.Sprintf("%s/%s/%s:%s", containerRegistryUrl, containerRegistryNamespace, repo.RepoName, repo.TagToBeReleased)
		newImageName := fmt.Sprintf("%s/%s/%s:release-%s", containerRegistryUrl, containerRegistryNamespace, repo.RepoName, repo.TagToBeReleased)

		fmt.Printf("Pulling image %s...\n", imageName)
		err := dockerPull(imageName, dryRun)
		if err != nil {
			return err
		}

		fmt.Printf("Tagging image %s...\n", imageName)
		err = dockerTag(imageName, newImageName, dryRun)
		if err != nil {
			return err
		}

		fmt.Printf("Pushing image %s...\n", newImageName)
		err = dockerPush(newImageName, dryRun)
		if err != nil {
			return err
		}
	}

	return nil
}

// Run command
// docker login <CONTAINER_REGISTRY_URL> --username username --password password
func dockerLogin(containerRegistryUrl string, username string, password string, dryRun bool) error {
	if dryRun {
		fmt.Printf("To execute: docker login %s --username %s --password %s\n", containerRegistryUrl, username, password)
		return nil
	}

	dockerCli, err := exec.LookPath("docker")
	if err != nil {
		fmt.Fprintf(os.Stderr, "docker not found in PATH: %v\n", err)
		os.Exit(1)
	}
	cmd := exec.Command(dockerCli, "login", containerRegistryUrl, "--username", username, "--password", password)

	_, err = cmd.CombinedOutput()

	return err
}

// Run command
// docker pull <CONTAINER_REGISTRY_URL>
func dockerPull(imageName string, dryRun bool) error {
	if dryRun {
		fmt.Printf("To execute: docker pull %s\n", imageName)
		return nil
	}

	dockerCli, err := exec.LookPath("docker")
	if err != nil {
		fmt.Fprintf(os.Stderr, "docker not found in PATH: %v\n", err)
		os.Exit(1)
	}
	cmd := exec.Command(dockerCli, "pull", imageName)

	_, err = cmd.CombinedOutput()

	return err
}

// Run command
// docker tag <CONTAINER_REGISTRY_URL> :release-xxxx
func dockerTag(imageName string, newImageName string, dryRun bool) error {
	if dryRun {
		fmt.Printf("To execute: docker tag %s %s\n", imageName, newImageName)
		return nil
	}

	dockerCli, err := exec.LookPath("docker")
	if err != nil {
		fmt.Fprintf(os.Stderr, "docker not found in PATH: %v\n", err)
		os.Exit(1)
	}
	cmd := exec.Command(dockerCli, "tag", imageName, newImageName)

	_, err = cmd.CombinedOutput()

	return err
}

// Run command
// docker push <CONTAINER_REGISTRY_URL>:release-xxxx
func dockerPush(imageName string, dryRun bool) error {
	if dryRun {
		fmt.Printf("To execute: docker push %s\n", imageName)
		return nil
	}

	dockerCli, err := exec.LookPath("docker")
	if err != nil {
		fmt.Fprintf(os.Stderr, "docker not found in PATH: %v\n", err)
		os.Exit(1)
	}
	cmd := exec.Command(dockerCli, "push", imageName)

	_, err = cmd.CombinedOutput()

	return err
}
