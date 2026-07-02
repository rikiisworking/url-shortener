from langgraph.graph import StateGraph, END
from typing import TypedDict
from langchain_anthropic import ChatAnthropic
from langchain_chroma import Chroma
from langchain_core.tools import tool
import os

# Load vector store (updated import)
vectorstore = Chroma(persist_directory="./chroma_db")

llm = ChatAnthropic(model="claude-sonnet-5")

class AgentState(TypedDict):
    task: str
    retrieved_context: str
    response: str

@tool
def write_file(file_path: str, content: str) -> str:
    """Write content to a file."""
    os.makedirs(os.path.dirname(file_path), exist_ok=True)
    with open(file_path, "w", encoding="utf-8") as f:
        f.write(content)
    return f"Successfully wrote to {file_path}"

tools = [write_file]
llm_with_tools = llm.bind_tools(tools)

def retrieve_context(state: AgentState):
    docs = vectorstore.similarity_search(state["task"], k=6)
    context = "\n\n".join([d.page_content for d in docs])
    return {"retrieved_context": context}

def generate_response(state: AgentState):
    prompt = f"""You are an expert Go backend engineer.

Task: {state['task']}

Relevant Code Context:
{state['retrieved_context']}

Follow the project architecture strictly (Handler → Service → Storage).
Generate the complete code changes needed.
Use the write_file tool to save the changes.
"""
    response = llm_with_tools.invoke(prompt)
    return {"response": response.content}

# Build graph
workflow = StateGraph(AgentState)
workflow.add_node("retrieve", retrieve_context)
workflow.add_node("generate", generate_response)

workflow.set_entry_point("retrieve")
workflow.add_edge("retrieve", "generate")
workflow.add_edge("generate", END)

app = workflow.compile()

# Run the task
result = app.invoke({
    "task": "Implement rate limiting middleware for POST /api/shorten using Redis (10 requests per minute per IP). Follow clean architecture. Add a basic test."
})

print("\n=== Agent Response ===\n")
print(result["response"])
