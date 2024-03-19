package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type Deployment struct {
	id          string
	url         string
	environment string
	selected    bool
}

type Project struct {
	id          string
	name        string
	deployments []Deployment
}

type Account struct {
	id       string
	name     string
	projects []Project
}

type model struct {
	apiKey string

	choices []Account
	cursor  int

	selectedAccountIndex int
	selectedProjectIndex int
}

func refreshData(apiKey string) ([]Account, error) {
	data := []Account{}

	var accountPage uint = 1

	for {
		accountResponse, getAccountError := getCloudflareAccounts(apiKey, accountPage)

		if getAccountError != nil {
			log.Panic(getAccountError)
			return data, getAccountError
		}

		if len(accountResponse.Result) == 0 {
			break
		}

		for _, account := range accountResponse.Result {
			projects := []Project{}

			var projectPage uint = 1

			for {
				proj, getProjectError := getPageProjects(apiKey, account.ID, projectPage)

				if getProjectError != nil {
					return data, getProjectError
				}

				if len(proj.Result) == 0 {
					break
				}

				for _, project := range proj.Result {
					deployments := []Deployment{}

					var deploymentPage uint = 1

					for {
						depl, err := getPageDeployments(apiKey, account.ID, project.Name, deploymentPage)
						if err != nil {
							return data, err
						}

						if len(depl.Result) == 0 {
							break
						}

						for _, d := range depl.Result {
							deployments = append(deployments, Deployment{id: d.ID, url: d.URL, environment: d.Environment, selected: false})
						}

						deploymentPage += 1
					}

					p := Project{id: project.ID, name: project.Name, deployments: deployments}

					projects = append(projects, p)
				}

				projectPage += 1
			}

			d := Account{
				id:       account.ID,
				name:     account.Name,
				projects: projects,
			}

			data = append(data, d)
		}

		accountPage += 1
	}

	return data, nil
}

func initialModel(apiKey string) model {
	acc, err := refreshData(apiKey)
	if err != nil {
		panic(err)
	}

	return model{
		apiKey: apiKey,

		choices: acc,
		cursor:  0,

		selectedAccountIndex: -1,
		selectedProjectIndex: -1,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor -= 1
			} else if m.selectedAccountIndex == -1 {
				if len(m.choices) != 0 {
					m.cursor = len(m.choices) - 1
				}
			} else if m.selectedProjectIndex == -1 {
				p := m.choices[m.selectedAccountIndex].projects

				if len(p) != 0 {
					m.cursor = len(p) - 1
				}
			} else {
				d := m.choices[m.selectedAccountIndex].projects[m.selectedProjectIndex].deployments

				if len(d) > 0 {
					m.cursor = len(d) - 1
				}
			}

		case "down", "j":
			if m.selectedAccountIndex == -1 {
				if m.cursor < len(m.choices)-1 {
					m.cursor += 1
				} else {
					m.cursor = 0
				}
			} else if m.selectedProjectIndex == -1 {
				if m.cursor < len(m.choices[m.selectedAccountIndex].projects)-1 {
					m.cursor += 1
				} else {
					m.cursor = 0
				}
			} else if m.cursor < len(m.choices[m.selectedAccountIndex].projects[m.selectedProjectIndex].deployments)-1 {
				m.cursor += 1
			} else {
				m.cursor = 0
			}

		case "b":
			if m.selectedProjectIndex != -1 {
				m.selectedProjectIndex = -1
			} else if m.selectedAccountIndex != -1 {
				m.selectedAccountIndex = -1
				m.selectedProjectIndex = -1
			}

			m.cursor = 0

		case " ":
			if m.selectedAccountIndex != -1 && m.selectedProjectIndex != -1 {
				m.choices[m.selectedAccountIndex].projects[m.selectedProjectIndex].deployments[m.cursor].selected = !m.choices[m.selectedAccountIndex].projects[m.selectedProjectIndex].deployments[m.cursor].selected
			}

		case "enter":
			if m.selectedAccountIndex == -1 {
				if len(m.choices[m.cursor].projects) > 0 {
					m.selectedAccountIndex = m.cursor
					m.selectedProjectIndex = -1
					m.cursor = 0
				}
			} else if m.selectedProjectIndex == -1 {
				if len(m.choices[m.selectedAccountIndex].projects[m.cursor].deployments) > 0 {
					m.selectedProjectIndex = m.cursor
					m.cursor = 0
				}
			} else {
				hasDeleted := false
				for _, account := range m.choices {
					for _, project := range account.projects {
						for _, deployment := range project.deployments {
							if deployment.selected {

								hasDeleted = true

								fmt.Printf("Deleting %s\n", deployment.url)
								deleteDeployment(m.apiKey, account.id, project.name, deployment.id)
							}
						}
					}
				}

				if hasDeleted {
					return m, tea.Quit
				}
			}
		}
	}

	return m, nil
}

func calculateStartEndIndexes(selected int, maxRows int, entries int) (int, int) {
	startIndex := selected - (maxRows / 2)

	if startIndex < 0 {
		startIndex = 0
	}

	endIndex := startIndex + maxRows

	if endIndex >= entries {
		endIndex = entries
		startIndex = endIndex - maxRows

		if startIndex < 0 {
			startIndex = 0
		}

	}

	return startIndex, endIndex
}

func printAccountOptions(choices []Account, selectedIndex int) string {
	s := ""

	maxRows := 25

	start, end := calculateStartEndIndexes(selectedIndex, maxRows, len(choices))

	for i, choice := range choices[start:end] {
		cursor := " "

		if selectedIndex == i+start {
			cursor = ">"
		} else if i == 0 && start > 0 {
			cursor = "▲"
		} else if i+start == end-1 && len(choices) > end {
			cursor = "▼"
		}

		s += fmt.Sprintf("%s %s (%d pages)\n", cursor, choice.name, len(choice.projects))
	}

	return s
}

func printProjectOptions(choices []Project, selectedIndex int) string {
	s := ""

	maxRows := 25

	start, end := calculateStartEndIndexes(selectedIndex, maxRows, len(choices))

	for i, choice := range choices[start:end] {
		cursor := " "

		if selectedIndex == i+start {
			cursor = ">"
		} else if i == 0 && start > 0 {
			cursor = "▲"
		} else if i+start == end-1 && len(choices) > end {
			cursor = "▼"
		}

		s += fmt.Sprintf("%s %s (%d deployment)\n", cursor, choice.name, len(choice.deployments))
	}

	return s
}

func printDeploymentOptions(choices []Deployment, selectedIndex int) string {
	s := ""

	maxRows := 25

	start, end := calculateStartEndIndexes(selectedIndex, maxRows, len(choices))

	for i, choice := range choices[start:end] {
		cursor := " "

		if selectedIndex == i+start {
			cursor = ">"
		} else if i == 0 && start > 0 {
			cursor = "▲"
		} else if i+start == end-1 && len(choices) > end {
			cursor = "▼"
		}

		checked := " "

		if choice.selected {
			checked = "X"
		}

		s += fmt.Sprintf("%s [%s] %s (%s)\n", cursor, checked, choice.url, choice.environment)
	}

	return s
}

func (m model) View() string {
	if m.selectedAccountIndex == -1 {
		s := "Choose account:\n"

		if len(m.choices) == 0 {
			s += "No accounts found!\n\n'q' to quit\n"
		} else {
			s += printAccountOptions(m.choices, m.cursor)

			s += "\n'q' to quit\n"

		}

		return s
	}

	acc := m.choices[m.selectedAccountIndex]

	if m.selectedProjectIndex == -1 {
		s := fmt.Sprintf("Choose project (%s):\n", acc.name)

		if len(acc.projects) == 0 {
			s += "No projects found!\n"
		} else {
			s += printProjectOptions(acc.projects, m.cursor)
		}

		s += "\n'q' to quit; 'b' to go back\n"

		return s
	}

	project := acc.projects[m.selectedProjectIndex]

	s := fmt.Sprintf("Choose deployments (%s - %s):\n", project.name, acc.name)

	if len(project.deployments) == 0 {
		s += "No deployments found!"
		s += "\n'q' to quit; 'b' to go back\n"
	} else {
		s += printDeploymentOptions(project.deployments, m.cursor)
		s += "\n'q' to quit; ' ' to select; 'b' to go back\n"
	}

	return s
}

func main() {
	// TODO: move to tui
	fmt.Println("What is your Cloudflare API key? (https://dash.cloudflare.com/profile/api-tokens)")

	API_KEY, _ := bufio.NewReader(os.Stdin).ReadString('\n')

	fmt.Print("\nLoading accounts...\n\n")

	p := tea.NewProgram(initialModel(strings.Replace(API_KEY, "\n", "", -1)))

	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
