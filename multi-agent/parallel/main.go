package main

import (
	"context"
	"fmt"
	"iter"
	"log"
	"math/rand/v2"
	"os"
	"time"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/agent/workflowagents/parallelagent"
	"google.golang.org/adk/agent/workflowagents/sequentialagent"
	"google.golang.org/adk/cmd/launcher/adk"
	"google.golang.org/adk/cmd/launcher/full"
	"google.golang.org/adk/model"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/adk/server/restapi/services"
	"google.golang.org/adk/session"
	"google.golang.org/genai"
)

func main() {
	// runAgent()
	runAgentV2()
}

func runAgent() {
	ctx := context.Background()

	subAgent1, err := agent.New(agent.Config{
		Name:        "my_custom_agent_1",
		Description: "A custom agent that responds with a greeting.",
		Run:         myAgent{id: 1}.Run,
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	subAgent2, err := agent.New(agent.Config{
		Name:        "my_custom_agent_2",
		Description: "A custom agent that responds with a greeting.",
		Run:         myAgent{id: 2}.Run,
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	parallelAgent, err := parallelagent.New(parallelagent.Config{
		AgentConfig: agent.Config{
			Name:        "parallel_agent",
			Description: "A parallel agent that runs sub-agents",
			SubAgents:   []agent.Agent{subAgent1, subAgent2},
		},
	})
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	config := &adk.Config{
		AgentLoader: services.NewSingleAgentLoader(parallelAgent),
	}

	l := full.NewLauncher()
	err = l.Execute(ctx, config, os.Args[1:])
	if err != nil {
		log.Fatalf("run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}

type myAgent struct {
	id int
}

func (a myAgent) Run(ctx agent.InvocationContext) iter.Seq2[*session.Event, error] {
	return func(yield func(*session.Event, error) bool) {
		for i := 0; i < 3; i++ {
			if !yield(&session.Event{
				LLMResponse: model.LLMResponse{
					Content: &genai.Content{
						Parts: []*genai.Part{
							{
								Text: fmt.Sprintf("Hello from MyAgent id: %v!\n", a.id),
							},
						},
					},
				},
			}, nil) {
				return
			}

			r := 1 + rand.IntN(5)
			time.Sleep(time.Duration(r) * time.Second)
		}
	}
}

func runAgentV2() {
	ctx := context.Background()
	modelName := "gemini-2.5-flash"
	model, err := gemini.NewModel(ctx, modelName, &genai.ClientConfig{})
	if err != nil {
		log.Fatalf("failed to create model: %v", err)
	}

	// --- 1. Define Researcher Sub-Agents (to run in parallel) ---
	researcher1, err := llmagent.New(llmagent.Config{
		Name:  "RenewableEnergyResearcher",
		Model: model,
		Instruction: `You are an AI Research Assistant specializing in energy.
 Research the latest advancements in 'renewable energy sources'.
 Use the Google Search tool provided.
 Summarize your key findings concisely (1-2 sentences).
 Output *only* the summary.`,
		Description: "Researches renewable energy sources.",
		OutputKey:   "renewable_energy_result",
	})
	if err != nil {
		log.Fatalf("failed to create researcher1 agent: %v", err)
	}
	researcher2, err := llmagent.New(llmagent.Config{
		Name:  "EVResearcher",
		Model: model,
		Instruction: `You are an AI Research Assistant specializing in transportation.
 Research the latest developments in 'electric vehicle technology'.
 Use the Google Search tool provided.
 Summarize your key findings concisely (1-2 sentences).
 Output *only* the summary.`,
		Description: "Researches electric vehicle technology.",
		OutputKey:   "ev_technology_result",
	})
	if err != nil {
		log.Fatalf("failed to create researcher2 agent: %v", err)
	}
	researcher3, err := llmagent.New(llmagent.Config{
		Name:  "CarbonCaptureResearcher",
		Model: model,
		Instruction: `You are an AI Research Assistant specializing in climate solutions.
 Research the current state of 'carbon capture methods'.
 Use the Google Search tool provided.
 Summarize your key findings concisely (1-2 sentences).
 Output *only* the summary.`,
		Description: "Researches carbon capture methods.",
		OutputKey:   "carbon_capture_result",
	})
	if err != nil {
		log.Fatalf("failed to create researcher3 agent: %v", err)
	}

	// --- 2. Create the ParallelAgent (Runs researchers concurrently) ---
	parallelResearchAgent, err := parallelagent.New(parallelagent.Config{
		AgentConfig: agent.Config{
			Name:        "ParallelWebResearchAgent",
			Description: "Runs multiple research agents in parallel to gather information.",
			SubAgents:   []agent.Agent{researcher1, researcher2, researcher3},
		},
	})
	if err != nil {
		log.Fatalf("failed to create parallel agent: %v", err)
	}

	// --- 3. Define the Merger Agent (Runs *after* the parallel agents) ---
	synthesisAgent, err := llmagent.New(llmagent.Config{
		Name:  "SynthesisAgent",
		Model: model,
		Instruction: `You are an AI Assistant responsible for combining research findings into a structured report.
 Your primary task is to synthesize the following research summaries, clearly attributing findings to their source areas. Structure your response using headings for each topic. Ensure the report is coherent and integrates the key points smoothly.
 **Crucially: Your entire response MUST be grounded *exclusively* on the information provided in the 'Input Summaries' below. Do NOT add any external knowledge, facts, or details not present in these specific summaries.**
 **Input Summaries:**

 *   **Renewable Energy:**
     {renewable_energy_result}

 *   **Electric Vehicles:**
     {ev_technology_result}

 *   **Carbon Capture:**
     {carbon_capture_result}

 **Output Format:**

 ## Summary of Recent Sustainable Technology Advancements

 ### Renewable Energy Findings
 (Based on RenewableEnergyResearcher's findings)
 [Synthesize and elaborate *only* on the renewable energy input summary provided above.]

 ### Electric Vehicle Findings
 (Based on EVResearcher's findings)
 [Synthesize and elaborate *only* on the EV input summary provided above.]

 ### Carbon Capture Findings
 (Based on CarbonCaptureResearcher's findings)
 [Synthesize and elaborate *only* on the carbon capture input summary provided above.]

 ### Overall Conclusion
 [Provide a brief (1-2 sentence) concluding statement that connects *only* the findings presented above.]

 Output *only* the structured report following this format. Do not include introductory or concluding phrases outside this structure, and strictly adhere to using only the provided input summary content.`,
		Description: "Combines research findings from parallel agents into a structured, cited report, strictly grounded on provided inputs.",
	})
	if err != nil {
		log.Fatalf("failed to create synthesis agent: %v", err)
	}

	// --- 4. Create the SequentialAgent (Orchestrates the overall flow) ---
	pipelineAgent, err := sequentialagent.New(sequentialagent.Config{
		AgentConfig: agent.Config{
			Name:        "ResearchAndSynthesisPipeline",
			Description: "Coordinates parallel research and synthesizes the results.",
			SubAgents:   []agent.Agent{parallelResearchAgent, synthesisAgent},
		},
	})
	if err != nil {
		log.Fatalf("failed to create sequential agent pipeline: %v", err)
	}
	rootAgent := pipelineAgent

	// The rootAgent can now be used by the ADK framework.
	log.Printf("Successfully created root agent: %s", rootAgent.Name())

	config := &adk.Config{
		AgentLoader: services.NewSingleAgentLoader(rootAgent),
	}
	l := full.NewLauncher()
	err = l.Execute(ctx, config, os.Args[1:])
	if err != nil {
		log.Fatalf("run failed: %v\n\n%s", err, l.CommandLineSyntax())
	}
}
