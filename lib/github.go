package lib

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/shurcooL/githubv4"
	"golang.org/x/oauth2"
)

type GithubClient struct {
	client *githubv4.Client
	ctx    context.Context
}

type ProjectDetails struct {
	ID           string
	FieldsByID   map[string]interface{}
	FieldsByName map[string]interface{}
	TypeMapping  *TypeMapping
	IssueFields  map[string]IssueField

	// SingleSelectFields map[string]SingleSelectField
	// Fields             map[string]Node
}

type SingleSelectField struct {
	ID      string
	Name    string
	Options map[string]Field `json:"options,omitempty"`
}

type Field struct {
	ID   string
	Name string
}

type UpdateIssueIssueTypeInput struct {
	IssueID     githubv4.ID  `json:"issueId"`
	IssueTypeID *githubv4.ID `json:"issueTypeId,omitempty"`
}

type AddAssigneesToAssignableInput struct {
	AssignableID githubv4.ID   `json:"assignableId"`
	AssigneeIDs  []githubv4.ID `json:"assigneeIds"`
}

type ProjectItem struct {
	Status    string
	StartDate string
	EndDate   string
	Size      string
	// IssueID is empty when the item is a pull request or a draft issue.
	IssueID string
}

type IssueField struct {
	ID      string
	Options map[string]string
}

type SetIssueFieldValueInput struct {
	IssueID     githubv4.ID                     `json:"issueId"`
	IssueFields []IssueFieldCreateOrUpdateInput `json:"issueFields"`
}

type IssueFieldCreateOrUpdateInput struct {
	FieldID              githubv4.ID  `json:"fieldId"`
	DateValue            *string      `json:"dateValue,omitempty"`
	SingleSelectOptionID *githubv4.ID `json:"singleSelectOptionId,omitempty"`
	Delete               *bool        `json:"delete,omitempty"`
}

func NewGithubClient() *GithubClient {
	src := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: os.Getenv("GITHUB_TOKEN")},
	)
	httpClient := oauth2.NewClient(context.Background(), src)

	client := githubv4.NewClient(httpClient)
	return &GithubClient{
		client: client,
		ctx:    context.Background(),
	}
}

func (g *GithubClient) UpdateProjectItem(projectID, itemID, fieldID string, value githubv4.ProjectV2FieldValue) error {
	var query struct {
		UpdateProjectV2ItemFieldValue struct {
			ProjectV2Item struct {
				ID githubv4.String
			} `graphql:"projectV2Item"`
		} `graphql:"updateProjectV2ItemFieldValue(input: $input)"`
	}

	fmt.Println("Updating project item")
	fmt.Println(projectID, itemID, fieldID, value.Date)
	input := githubv4.UpdateProjectV2ItemFieldValueInput{
		ProjectID: githubv4.ID(projectID),
		ItemID:    githubv4.ID(itemID),
		FieldID:   githubv4.ID(fieldID),
		Value:     value,
	}

	return g.client.Mutate(g.ctx, &query, input, nil)
}

func (g *GithubClient) FetchProjectItem(projectItemID string) (*ProjectItem, error) {
	var query struct {
		Node struct {
			ID            githubv4.String
			ProjectV2Item struct {
				CurrentStatus struct {
					ProjectV2ItemFieldSingleSelectValue struct {
						Name githubv4.String
					} `graphql:"... on ProjectV2ItemFieldSingleSelectValue"`
				} `graphql:"currentStatus: fieldValueByName(name: \"Status\")"`
				CurrentStartDate struct {
					ProjectV2ItemFieldDateValue struct {
						Date      githubv4.String
						UpdatedAt githubv4.Date
					} `graphql:"... on ProjectV2ItemFieldDateValue"`
				} `graphql:"currentStartDate: fieldValueByName(name: \"Start date\")"`
				CurrentEndDate struct {
					ProjectV2ItemFieldDateValue struct {
						Date      githubv4.String
						UpdatedAt githubv4.Date
					} `graphql:"... on ProjectV2ItemFieldDateValue"`
				} `graphql:"currentEndDate: fieldValueByName(name: \"End date\")"`
				CurrentSize struct {
					ProjectV2ItemFieldSingleSelectValue struct {
						Name githubv4.String
					} `graphql:"... on ProjectV2ItemFieldSingleSelectValue"`
				} `graphql:"currentSize: fieldValueByName(name: \"Size\")"`
				Content struct {
					Issue struct {
						ID githubv4.String
					} `graphql:"... on Issue"`
				}
			} `graphql:"... on ProjectV2Item"`
		} `graphql:"node(id: $projectItemID)"`
	}
	variables := map[string]interface{}{
		"projectItemID": githubv4.ID(projectItemID),
	}
	err := g.client.Query(g.ctx, &query, variables)
	if err != nil {
		return nil, err
	}

	startDateStr := query.Node.ProjectV2Item.CurrentStartDate.ProjectV2ItemFieldDateValue.Date
	endDateStr := query.Node.ProjectV2Item.CurrentEndDate.ProjectV2ItemFieldDateValue.Date
	return &ProjectItem{
		Status:    string(query.Node.ProjectV2Item.CurrentStatus.ProjectV2ItemFieldSingleSelectValue.Name),
		StartDate: string(startDateStr),
		EndDate:   string(endDateStr),
		Size:      string(query.Node.ProjectV2Item.CurrentSize.ProjectV2ItemFieldSingleSelectValue.Name),
		IssueID:   string(query.Node.ProjectV2Item.Content.Issue.ID),
	}, nil

}

func (g *GithubClient) ProjectDetails(organization string, projectNumber int) (*ProjectDetails, error) {
	var orgInfoQuery struct {
		Organization struct {
			ProjectV2 struct {
				ID     githubv4.String
				Fields struct {
					Nodes []struct {
						ProjectV2Field struct {
							ID   githubv4.String
							Name githubv4.String
						} `graphql:"... on ProjectV2Field"`
						ProjectV2SingleSelectField struct {
							ID      githubv4.String
							Name    githubv4.String
							Options []struct {
								ID   githubv4.String
								Name githubv4.String
							}
						} `graphql:"... on ProjectV2SingleSelectField"`
						ProjectV2IterationField struct {
							ID            githubv4.String
							Name          githubv4.String
							Configuration struct {
								Iterations []struct {
									ID        githubv4.String
									StartDate githubv4.String
								}
							}
						} `graphql:"... on ProjectV2IterationField"`
					} `graphql:"nodes"`
				} `graphql:"fields(first: 100)"`
			} `graphql:"projectV2(number: $projectNumber)"`
			IssueTypes struct {
				Nodes []struct {
					ID   githubv4.String
					Name githubv4.String
				} `graphql:"nodes"`
			} `graphql:"issueTypes(first: 100)"`
			IssueFields struct {
				Nodes []struct {
					IssueFieldDate struct {
						ID   githubv4.String
						Name githubv4.String
					} `graphql:"... on IssueFieldDate"`
					IssueFieldSingleSelect struct {
						ID      githubv4.String
						Name    githubv4.String
						Options []struct {
							ID   githubv4.String
							Name githubv4.String
						}
					} `graphql:"... on IssueFieldSingleSelect"`
				} `graphql:"nodes"`
			} `graphql:"issueFields(first: 100)"`
		} `graphql:"organization(login: $organization)"`
	}
	variables := map[string]interface{}{
		"organization":  githubv4.String(organization),
		"projectNumber": githubv4.Int(projectNumber),
	}
	err := g.client.Query(g.ctx, &orgInfoQuery, variables)
	if err != nil {
		return nil, err
	}

	projectDetails := &ProjectDetails{}
	projectDetails.ID = string(orgInfoQuery.Organization.ProjectV2.ID)
	projectDetails.FieldsByName = make(map[string]interface{})
	projectDetails.FieldsByID = make(map[string]interface{})
	projectDetails.TypeMapping = NewTypeMapping()

	for _, field := range orgInfoQuery.Organization.ProjectV2.Fields.Nodes {
		var fieldValue interface{}
		var fieldName, fieldID string

		if field.ProjectV2Field.Name != "" {
			fieldName = string(field.ProjectV2Field.Name)
			fieldID = string(field.ProjectV2Field.ID)
			fieldValue = Field{
				ID:   string(field.ProjectV2Field.ID),
				Name: string(field.ProjectV2Field.Name),
			}
		}

		if field.ProjectV2SingleSelectField.Name != "" {
			fieldName = string(field.ProjectV2SingleSelectField.Name)
			fieldID = string(field.ProjectV2SingleSelectField.ID)

			optionsMap := make(map[string]Field)
			for _, option := range field.ProjectV2SingleSelectField.Options {
				optionsMap[string(option.ID)] = Field{
					ID:   string(option.ID),
					Name: string(option.Name),
				}
			}

			fieldValue = SingleSelectField{
				ID:      string(field.ProjectV2SingleSelectField.ID),
				Name:    fieldName,
				Options: optionsMap,
			}
		}

		projectDetails.FieldsByName[fieldName] = fieldValue
		projectDetails.FieldsByID[fieldID] = fieldValue
	}

	for _, issueType := range orgInfoQuery.Organization.IssueTypes.Nodes {
		issueTypeName := string(issueType.Name)
		issueTypeID := string(issueType.ID)
		projectDetails.TypeMapping.SetTypeID(issueTypeName, issueTypeID)
	}

	projectDetails.IssueFields = make(map[string]IssueField)
	for _, field := range orgInfoQuery.Organization.IssueFields.Nodes {
		if field.IssueFieldDate.Name != "" {
			projectDetails.IssueFields[string(field.IssueFieldDate.Name)] = IssueField{ID: string(field.IssueFieldDate.ID)}
		}
		if field.IssueFieldSingleSelect.Name != "" {
			options := make(map[string]string)
			for _, option := range field.IssueFieldSingleSelect.Options {
				options[string(option.Name)] = string(option.ID)
			}
			projectDetails.IssueFields[string(field.IssueFieldSingleSelect.Name)] = IssueField{
				ID:      string(field.IssueFieldSingleSelect.ID),
				Options: options,
			}
		}
	}

	return projectDetails, nil

}

func (g *GithubClient) FieldIDs(projectID string) (map[string]string, error) {
	var query struct {
		Node struct {
			ProjectV2 struct {
				Fields struct {
					Nodes []struct {
						ProjectV2FieldCommon struct {
							ID   githubv4.String
							Name githubv4.String
						} `graphql:"... on ProjectV2FieldCommon"`
					} `graphql:"nodes"`
				} `graphql:"fields(first: 100)"`
			} `graphql:"... on ProjectV2"`
		} `graphql:"node(id: $id)"`
	}
	variables := map[string]interface{}{
		"id": githubv4.ID(projectID),
	}
	err := g.client.Query(g.ctx, &query, variables)
	if err != nil {
		return nil, err
	}
	fieldIDs := make(map[string]string)
	for _, field := range query.Node.ProjectV2.Fields.Nodes {
		fieldIDs[strings.ToLower(string(field.ProjectV2FieldCommon.Name))] = string(field.ProjectV2FieldCommon.ID)
	}
	return fieldIDs, err
}

func (g *GithubClient) AddNodeToProject(projectID string, nodeID string) (string, error) {
	var mutation struct {
		AddProjectV2ItemById struct {
			Item struct {
				ID string `graphql:"id"`
			} `graphql:"item"`
		} `graphql:"addProjectV2ItemById(input: $input)"`
	}
	input := githubv4.AddProjectV2ItemByIdInput{
		ProjectID: githubv4.ID(projectID),
		ContentID: githubv4.ID(nodeID),
	}

	err := g.client.Mutate(g.ctx, &mutation, input, nil)
	if err != nil {
		fmt.Printf("[DEBUG] Mutation error: %+v\n", err)
		return "", err
	}
	fmt.Printf("[DEBUG] Mutation result: %+v\n", mutation)
	return mutation.AddProjectV2ItemById.Item.ID, nil
}

func (g *GithubClient) UpdateIssueType(issueID, issueTypeID string) error {
	var mutation struct {
		UpdateIssueIssueType struct {
			Issue struct {
				ID githubv4.String
			} `graphql:"issue"`
		} `graphql:"updateIssueIssueType(input: $input)"`
	}

	input := UpdateIssueIssueTypeInput{
		IssueID:     githubv4.ID(issueID),
		IssueTypeID: githubv4.NewID(githubv4.ID(issueTypeID)),
	}

	err := g.client.Mutate(g.ctx, &mutation, input, nil)
	if err != nil {
		fmt.Printf("[DEBUG] Mutation error: %+v\n", err)
		return err
	}
	fmt.Printf("[DEBUG] Mutation result: %+v\n", mutation)

	return nil
}

func (g *GithubClient) AssignPullRequestToUser(pullRequestNodeID, login string) error {
	var userQuery struct {
		User struct {
			ID githubv4.String
		} `graphql:"user(login: $login)"`
	}
	userQueryVars := map[string]interface{}{
		"login": githubv4.String(login),
	}
	if err := g.client.Query(g.ctx, &userQuery, userQueryVars); err != nil {
		return err
	}

	var mutation struct {
		AddAssigneesToAssignable struct {
			ClientMutationID githubv4.String
		} `graphql:"addAssigneesToAssignable(input: $input)"`
	}
	input := AddAssigneesToAssignableInput{
		AssignableID: githubv4.ID(pullRequestNodeID),
		AssigneeIDs:  []githubv4.ID{githubv4.ID(userQuery.User.ID)},
	}
	return g.client.Mutate(g.ctx, &mutation, input, nil)
}

func (g *GithubClient) SetOrClearIssueFieldValue(issueID string, value IssueFieldCreateOrUpdateInput) error {
	if value.DateValue == nil && value.SingleSelectOptionID == nil {
		clear := true
		value.Delete = &clear
	}

	var mutation struct {
		SetIssueFieldValue struct {
			ClientMutationID githubv4.String
		} `graphql:"setIssueFieldValue(input: $input)"`
	}
	input := SetIssueFieldValueInput{
		IssueID:     githubv4.ID(issueID),
		IssueFields: []IssueFieldCreateOrUpdateInput{value},
	}
	return g.client.Mutate(g.ctx, &mutation, input, nil)
}
