import LLM.Ollama as ollama

MyLLM =  ollama.OllamaLLM()


chain_of_thought_prompts = [
    # 1. Problem Analysis
    "Analyze the input and determine the user intent, domain, and required response type.",
    
    "Rephrase the problem in your own words to confirm understanding.",
    
    "Create a Output checks checks.",
    
    # 2. Context Gathering

    # 3. Hypothesis Generation
    # "Generate 2-4 alternative solutions or reasoning paths for the problem."
    # 4. Evaluation & Reasoning
    # "Rank solutions from best to worst and justify the ranking.",
    "Select the single best solution and explain why it is preferred.",

    # 5. Decision & Planning
    "Create a step-by-step plan to execute the chosen solution.",

    # 6. Action Execution
    "Perform the reasoning steps and generate the result.",

    # 7. Reflection / Self-Check
    "Create a solution check.",
    "perform the check."
    # 8. Final Output
    "Perform Output checks"
    "Output the answer.",
]


def reasoning(Prompt):
    resons = []
    
    for i in range (len(chain_of_thought_prompts)):
        print(chain_of_thought_prompts[i],flush=True)
        print("---------------------------------",flush=True)
        
        prompt = ""
        if i==0:
            prompt =  Prompt +" \n " + chain_of_thought_prompts[i]
        else:
            prompt = chain_of_thought_prompts[i]
        

        prompt+=" Respond concisely in less than 4 to 5 sentences."
        # print(prompt,flush=True)
        
        reson = ""
        for chunk in MyLLM.prompt(prompt, stream=True):
            reson+= chunk
            print(chunk, end="", flush=True)
            
        resons.append(reson)
        # print(reson,flush=True)
        print("\n\n",flush=True)
    
    for chunk in MyLLM.prompt("Final answer ??", stream=True):
        reson+= chunk
        print(chunk, end="", flush=True)
        

while(1):
    inp = str(input("user_input:"))
    if inp == "0":
        inp = "is it true that , "
        
    if inp == "1":
        inp = "Describ the inception movie of christofar nolan"
    
    inp ="""[7, 2, 9, 4, 3, 8 ,2,45,13,2,5,4]
Sort the array in ascending order.
Sort the array in descending order.
do it manually .no coding.
        """
        
    reasoning(str(inp))
    break