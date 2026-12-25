export type AIProviderID =
  | 'gemini'
  | 'openai'
  | 'anthropic'
  | 'openrouter'
  | 'deepseek'
  | 'xai'
  | 'mistral'
  | 'qwen'
  | 'ollama'
  | 'lmstudio'
  | 'custom';

export type AIReasoningEffort = 'low' | 'medium' | 'high';

export type QwenRegion = 'intl' | 'us' | 'cn';

export interface AIProviderMeta {
  id: AIProviderID;
  label: string;
  shortLabel: string;
  group: 'Cloud AI' | 'Free Offline AI (This PC)' | 'Custom Provider';
  subtitle: string;
  defaultModel: string;
  curatedModels: string[];
  secretKey: string;
  isLocal?: boolean;
  isCustom?: boolean;
  keyPlaceholder: string;
  defaultLocalUrl?: string;
}

export const AI_PROVIDERS: AIProviderMeta[] = [
  {
    id: 'gemini',
    label: 'Google Gemini (Helium)',
    shortLabel: 'Google Gemini',
    group: 'Cloud AI',
    subtitle: 'Fast visual planning with free Google AI Studio tier',
    defaultModel: 'gemini-helium',
    curatedModels: ['gemini-helium', 'gemini-4-neon', 'gemini-4-carbon'],
    secretKey: 'gemini',
    keyPlaceholder: 'Paste Google Gemini API Key (AIza...)...'
  },
  {
    id: 'openai',
    label: 'OpenAI (ChatGPT)',
    shortLabel: 'OpenAI (ChatGPT)',
    group: 'Cloud AI',
    subtitle: 'Balanced GPT-6 reasoning & layout edits',
    defaultModel: 'gpt-6.2-sol',
    curatedModels: ['gpt-6.2-sol', 'gpt-6-luna', 'gpt-6.3-astra'],
    secretKey: 'openai',
    keyPlaceholder: 'Paste OpenAI API Key (sk-...)...'
  },
  {
    id: 'anthropic',
    label: 'Anthropic (Claude)',
    shortLabel: 'Anthropic (Claude)',
    group: 'Cloud AI',
    subtitle: 'Clean UI structure & polished copywriting',
    defaultModel: 'claude-sonnet-5-6',
    curatedModels: ['claude-sonnet-5-6', 'claude-haiku-5-5', 'claude-opus-5-6', 'claude-fable-5-2'],
    secretKey: 'anthropic',
    keyPlaceholder: 'Paste Anthropic API Key (sk-ant-...)...'
  },
  {
    id: 'openrouter',
    label: 'OpenRouter (100+ Models)',
    shortLabel: 'OpenRouter',
    group: 'Cloud AI',
    subtitle: '1 key for 300+ cloud & free models',
    defaultModel: 'openrouter/auto',
    curatedModels: [
      'openrouter/auto',
      'google/gemini-helium',
      'anthropic/claude-sonnet-5-6',
      'openai/gpt-6.2-sol',
      'deepseek/deepseek-flash'
    ],
    secretKey: 'openrouter',
    keyPlaceholder: 'Paste OpenRouter API Key (sk-or-v1-...)...'
  },
  {
    id: 'deepseek',
    label: 'DeepSeek (V4 Flash)',
    shortLabel: 'DeepSeek',
    group: 'Cloud AI',
    subtitle: 'Fast, low-cost DeepSeek V4 reasoning',
    defaultModel: 'deepseek-flash',
    curatedModels: ['deepseek-flash', 'deepseek-v4-pro'],
    secretKey: 'deepseek',
    keyPlaceholder: 'Paste DeepSeek API Key (sk-...)...'
  },
  {
    id: 'xai',
    label: 'xAI (Grok)',
    shortLabel: 'xAI (Grok)',
    group: 'Cloud AI',
    subtitle: 'Grok 4 reasoning & rapid layout edits',
    defaultModel: 'grok-4.6',
    curatedModels: ['grok-4.6', 'grok-4.7', 'grok-4.5'],
    secretKey: 'xai',
    keyPlaceholder: 'Paste xAI API Key (xai-...)...'
  },
  {
    id: 'mistral',
    label: 'Mistral AI',
    shortLabel: 'Mistral AI',
    group: 'Cloud AI',
    subtitle: 'European AI with auto-updated models',
    defaultModel: 'mistral-medium-latest',
    curatedModels: ['mistral-medium-latest', 'mistral-small-latest', 'mistral-large-latest', 'devstral-latest'],
    secretKey: 'mistral',
    keyPlaceholder: 'Paste Mistral API Key...'
  },
  {
    id: 'qwen',
    label: 'Qwen (Alibaba Cloud)',
    shortLabel: 'Qwen (Alibaba)',
    group: 'Cloud AI',
    subtitle: 'Qwen Plus & Flash via Model Studio',
    defaultModel: 'qwen-plus',
    curatedModels: ['qwen-plus', 'qwen-flash', 'qwen-max'],
    secretKey: 'qwen',
    keyPlaceholder: 'Paste DashScope / Model Studio API Key...'
  },
  {
    id: 'ollama',
    label: 'Ollama (Free Offline AI)',
    shortLabel: 'Ollama (Local PC)',
    group: 'Free Offline AI (This PC)',
    subtitle: '100% free & private on this computer',
    defaultModel: 'llama3.2',
    curatedModels: [],
    secretKey: 'ollama_url',
    isLocal: true,
    defaultLocalUrl: 'http://127.0.0.1:11434',
    keyPlaceholder: 'Default on this PC (http://127.0.0.1:11434)'
  },
  {
    id: 'lmstudio',
    label: 'LM Studio (Free Offline AI)',
    shortLabel: 'LM Studio (Local PC)',
    group: 'Free Offline AI (This PC)',
    subtitle: 'Beginner-friendly local desktop AI server',
    defaultModel: 'local-model',
    curatedModels: [],
    secretKey: 'lmstudio_url',
    isLocal: true,
    defaultLocalUrl: 'http://127.0.0.1:1234/v1',
    keyPlaceholder: 'Default on this PC (http://127.0.0.1:1234/v1)'
  },
  {
    id: 'custom',
    label: 'Custom AI Provider',
    shortLabel: 'Custom Provider',
    group: 'Custom Provider',
    subtitle: 'Any OpenAI-compatible API (Groq, Together, Jan, vLLM)',
    defaultModel: '',
    curatedModels: [],
    secretKey: 'custom_url',
    isCustom: true,
    keyPlaceholder: 'Paste API Key (optional for localhost)...'
  }
];

export const QWEN_REGIONS: Array<{ id: QwenRegion; label: string; hint: string }> = [
  { id: 'intl', label: 'Intl (SG)', hint: 'dashscope-intl.aliyuncs.com' },
  { id: 'us', label: 'US (VA)', hint: 'dashscope-us.aliyuncs.com' },
  { id: 'cn', label: 'China (BJ)', hint: 'dashscope.aliyuncs.com' }
];

export const CUSTOM_PROVIDER_PRESETS: Array<{ label: string; url: string; model: string }> = [
  { label: 'Groq', url: 'https://api.groq.com/openai/v1', model: 'llama-3.3-70b-versatile' },
  { label: 'Together AI', url: 'https://api.together.xyz/v1', model: 'meta-llama/Llama-3.3-70B-Instruct-Turbo' },
  { label: 'Jan (Local)', url: 'http://127.0.0.1:1337/v1', model: 'local-model' }
];

export function getAIProviderMeta(id: string): AIProviderMeta {
  return AI_PROVIDERS.find((p) => p.id === id) || AI_PROVIDERS[0];
}
