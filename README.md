**[ЧАСТЬ 1: API](#2)**  
&emsp;**[1.1 Получить слова по уровню CEFR](#1.1)**  
&emsp;**[1.2 Получить слова из текста](#1.2)**  

------------------------------------------------------------

#### <a name="1.1">1.1 Получить слова по уровню CEFR:</a>

**URL:**  
&emsp;`http://shippings.ovp.k8s.{cluster}/api/v1/words-by-cefr/get`

**METHOD:** POST

**Headers:**


&emsp;`Content-Type: application/json`

**Request body:**
```json5
{
  "level": "A1",
  "pos": ["VERB", "ADV"]
}
```

**Response body:**
```json5
[
  {
    "lemma": "dog", 
    "pos": "VERB"
  },
  //...
]
```

#### <a name="1.2">1.2 Получить слова из текста:</a>

**URL:**  
&emsp;`http://shippings.ovp.k8s.{cluster}/api/v1/words-from-text/get"`

**METHOD:** POST

**Headers:**


&emsp;`Content-Type: application/json`

**Request body:**
```json5
{
  "text": "Text",
  "parameters": {
    "words_limit": 50,
    "freq_parameters": {
      "local_min": 0.1,
      "local_max": 0.9,
      "global_min": 0.05,
      "global_max": 0.95
    },
    "topic_parameters": {
      "embedding": [0.12, -0.45, 0.88, 0.03],
      "is_exclude": false,
      "threshold": 0.55
    },
    "pos": ["NOUN", "VERB"],
    "word_lang": "en"
  }
}
```

**Response body:**
```json5
{
  "words": [
    {
      "lemma": "run",
      "pos": "VERB",
      "lang": "en",
      "original": "running",
      "context": "He is running fast.",
      "similarity": 0.92,
      "global_freq_percentile": 0.76,
      "local_freq_percentile": 0.81
    },
    {
      "lemma": "house",
      "pos": "NOUN",
      "lang": "en",
      "original": "house",
      "context": "The house is big.",
      "similarity": 0.88,
      "global_freq_percentile": 0.65,
      "local_freq_percentile": 0.72
    },//...
  ]
}
```
