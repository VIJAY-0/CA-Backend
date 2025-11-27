from LLM.llm import LLM
import requests
from typing import List
import json

class OllamaLLM(LLM):
    OLLAMA_URL = "http://localhost:11434/api/chat"

    MODEL_NAME = "llama3.2:1b"  # change this to any available ollama model

    def __init__(self, history: List[LLM.Message] = [] , MODEL = ""):
        self.history = []
        if MODEL:
            OllamaLLM.MODEL_NAME = MODEL
        
        for item in history:
            self.history.append({
                "role": item["role"],
                "content": item["content"]
            })

    def generate_content(self, prompts,stream=False):
        hist = [{"role": "user", "content": prompt} for prompt in prompts]
     
        payload = {
            "model": self.MODEL_NAME,
            "stream": stream,  # ←  streaming
            "messages": hist
        }
     
        if not stream:
        # Non-streaming (current behavior)
            response = requests.post(self.OLLAMA_URL, json=payload)
            obj = response.json()
            try:
                resp =obj["message"]["content"]
                self.history.append({
                    "role": "assistant",
                    "content": resp
                })
                
                return resp
            except KeyError:
                return obj
        else:
            with requests.post(self.OLLAMA_URL, json=payload, stream=True) as r:
                r.raise_for_status()
                resp = ""
                for line in r.iter_lines(decode_unicode=True):
                    if line.strip():  # skip empty lines
                        try:
                            obj = json.loads(line)
                            if "message" in obj and "content" in obj["message"]:
                                chunk = obj["message"]["content"]
                                resp +=chunk 
                                yield chunk  # yield piece by piece
                        except :
                            continue
                    resp+=" "
                self.history.append({
                    "role": "assistant",
                    "content": resp
                })
                

    def prompt(self, prompt ,stream=False):
        self.history.append({
            "role": "user",
            "content": prompt
        })
        
        payload = {
            "model": self.MODEL_NAME,
            "stream": stream,  # ← disables streaming
            "messages": self.history
        }
        
        if not stream:
        # Non-streaming (current behavior)
            response = requests.post(self.OLLAMA_URL, json=payload)
            obj = response.json()
            try:
                resp =obj["message"]["content"]
                self.history.append({
                    "role": "assistant",
                    "content": resp
                })
                return resp
            
            except KeyError:
                return obj
        else:
            with requests.post(self.OLLAMA_URL, json=payload, stream=True) as r:
                r.raise_for_status()
                resp = ""
                for line in r.iter_lines(decode_unicode=True):
                    if line.strip():  # skip empty lines
                        try:
                            obj = json.loads(line)
                            if "message" in obj and "content" in obj["message"]:
                                chunk = obj["message"]["content"]
                                resp +=chunk 
                                yield chunk  # yield piece by piece
                        except :
                            continue
                    resp+=" "
                self.history.append({
                    "role": "assistant",
                    "content": resp
                })
                
                        
    def get_history(self):
        return [LLM.Message(role=item["role"], content=item["content"]) for item in self.history]
