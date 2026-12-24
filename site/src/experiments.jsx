// Every test run while building llmw, newest first.
// Each entry: what we asked, how we measured, the numbers, what we learned,
// the limits, and where it stands in llmw. Text is [en, ko].
// Only invented example data since 2026-12-14; never a user's real plans.

export const STATUS = {
  released: ['In llmw 0.1.0-beta.2', '0.1.0-beta.2에 들어 있음'],
  next: ['Merged for the next version, not released yet', '다음 버전에 들어감 (아직 릴리스 전)'],
  review: ['Under review, not released', '검토 중 (릴리스 전)'],
  server: ['Chosen as the direction for the server edition, in development', '서버 버전의 방향으로 정함 (개발 중)'],
  open: ['Experiment only, nothing decided', '실험만 (아직 정하지 않음)'],
};

export const EXPERIMENTS = [
  {
    id: 'multi-ai',
    date: '2026-12-24',
    status: 'open',
    title: ['Measuring llmw again with examples from three AIs', '세 AI가 만든 많은 예시로 다시 재기'],
    question: [
      'The earlier tests used a few dozen examples, and Claude wrote the documents, the answers and the rules. Do the results hold with many more examples made by different AIs?',
      '앞선 시험은 예시가 수십 개였고 문서, 정답, 규칙을 모두 Claude가 만들었습니다. 여러 AI가 만든 훨씬 많은 예시로 재도 결과가 같을까요?',
    ],
    how: [
      ['Claude, GPT and Grok (claude-sonnet-5-6, gpt-6.1-sol, grok-4.7) wrote 384 documents for 24 invented companies. One AI wrote the documents, another wrote the questions, and the two that did not write the questions answered them separately. Only questions where the answers agreed were used.', 'Claude, GPT, Grok(claude-sonnet-5-6, gpt-6.1-sol, grok-4.7)이 지어낸 회사 24곳의 문서 384개를 썼습니다. 한 AI가 문서를 쓰면 다른 AI가 문제를 내고, 문제를 내지 않은 두 AI가 따로 답했습니다. 답이 서로 맞은 문제만 썼습니다.'],
      ['No AI saw the rules inside llmw, and no rule was changed after seeing the examples.', '어떤 AI에도 llmw의 규칙을 보여 주지 않았고, 예시를 본 뒤 규칙을 고치지도 않았습니다.'],
      ['Keywords: the correct ones are words that at least two of the three AIs picked.', '키워드는 세 AI 가운데 둘 이상이 고른 말을 정답으로 삼았습니다.'],
    ],
    table: {
      caption: ['How often llmw got it right', 'llmw가 맞힌 비율'],
      head: [['What', '기능'], ['Earlier tests', '앞선 시험'], ['This test', '이번 시험']],
      rows: [
        [['Something to save was collected', '담아야 할 말을 담음'], '35~57%', '51.3% (403/786)'],
        [['Something not worth saving was collected (lower is better)', '담지 말아야 할 말을 담음 (낮을수록 좋음)'], '0~5%', '1.2% (8/651)'],
        [['Search today, right document in the top 5', '지금 찾기, 정답 문서가 5위 안'], '-', '22.3% (127/570)'],
        [['Search with the new ranking, top 5', '새 순위로 찾기, 5위 안'], '-', '64.6% (368/570)'],
        [['Same-word suggestions, right word among 6', '같은 말 후보 6개 안에 정답'], '70% (44/63)', '37.8% (135/357)'],
        [['Keywords picked by rules, exact match', '규칙으로 뽑은 키워드, 똑같을 때만'], '60% (61/101)', '21.2% (490/2315)'],
      ],
    },
    learned: [
      ['The rules that collect things to save rarely pick up anything wrong but miss about half. This matches the earlier tests.', '저장할 말을 모으는 규칙은 엉뚱한 것을 거의 담지 않지만 절반쯤 놓칩니다. 앞선 시험과 같습니다.'],
      ['Search today works when the words are the ones in the document (127 of 144) and found nothing for sentences, typos, English or other words. The new ranking found 118 of 141 sentences and 64 of 71 typos, but only 12 of 142 questions that used different words with the same meaning.', '지금 찾기는 문서에 쓴 낱말로 칠 때 잘 찾고(144개 중 127개), 말하듯 묻기, 오타, 영어, 다른 말로는 하나도 찾지 못했습니다. 새 순위는 말하듯 물은 141개 중 118개, 오타 71개 중 64개를 찾았지만, 뜻만 같은 다른 말로 물은 것은 142개 중 12개만 찾았습니다.'],
      ['For 96 questions with no answer, search today stayed quiet every time. The new ranking showed something for 69.', '답이 없는 질문 96개에서 지금 찾기는 늘 조용했고, 새 순위는 69개에서 무언가를 보여 줬습니다.'],
      ['Our earlier keyword result was too good. On the same answers, leaving out words with numbers, the AIs got 39 to 79% and the rules 25 to 27%, so "keywords do not need a model" does not hold here.', '앞선 키워드 시험은 실제보다 좋게 나왔습니다. 숫자가 든 말을 빼고 같은 정답으로 견주면 AI는 39~79%, 규칙은 25~27%를 맞혔습니다. "키워드에는 모델이 필요 없다"는 결론은 이번 예시에서는 맞지 않습니다.'],
    ],
    limits: [
      ['The AIs were asked to write sentences whose meaning is clear on its own, so real conversations are harder.', 'AI에게 한 마디만 봐도 뜻이 분명한 말을 써 달라고 했으므로, 실제 대화는 더 어렵습니다.'],
      ['Each wiki has only 16 documents, which makes search easier than in a large wiki.', '위키마다 문서가 16개뿐이라 큰 위키보다 찾기 쉽습니다.'],
      ['The keyword answers come from AIs, which may favour AIs. Small local models have not been measured on these examples yet.', '키워드 정답을 AI들이 정해 AI에게 유리할 수 있습니다. 작은 로컬 모델은 이 예시로 아직 재지 않았습니다.'],
      ['With three AIs, one of the two that checked the answers had also written the documents. Gemini could not be used this time.', 'AI가 셋이라, 답을 확인한 둘 가운데 하나는 문서를 쓴 AI입니다. Gemini는 이번에 쓰지 못했습니다.'],
    ],
    note: [
      'The new ranking and the same-word suggestions are under review and not released. Nothing in llmw has changed because of this test yet.',
      '새 순위와 같은 말 후보는 검토 중이고 아직 릴리스되지 않았습니다. 이 시험 때문에 llmw에서 바꾼 것은 아직 없습니다.',
    ],
  },
  {
    id: 'keep-llm',
    date: '2026-12-23',
    status: 'open',
    title: ['Picking what to save with a small local model', '작은 로컬 모델로 저장할 말 고르기'],
    question: [
      'llmw collects decisions, preferences and corrections from what users say, using word rules. Can a small model running on the user\'s own computer catch what the rules miss?',
      'llmw는 사용자가 한 말에서 결정·취향·바로잡은 말을 낱말 규칙으로 골라 후보로 모읍니다. 규칙이 놓치는 말을 사용자 컴퓨터에서 도는 작은 모델이 더 잘 고를 수 있을까요?',
    ],
    how: [
      ['Three rounds on a Mac (Apple M2 Pro, 32 GB) with Ollama. Every round used new invented sentences that had never been used to tune anything.', 'Mac(Apple M2 Pro, 메모리 32GB)에서 Ollama로 세 번 쟀습니다. 매번 무엇을 고르는 데도 쓰지 않은 새 예시 문장을 썼습니다.'],
      ['The model works together with the rules. A pass was set before the runs: at most 9 missed and 3 wrongly kept out of 40.', '모델은 규칙과 함께 씁니다. 통과 기준은 미리 정했습니다: 40개 중 놓침 9개, 잘못 담음 3개 이하.'],
    ],
    table: {
      caption: ['Round 3: 80 new sentences, 40 to keep and 40 to leave alone', '시험 3: 새 문장 80개 (담을 말 40, 그냥 둘 말 40)'],
      head: [['Method', '방식'], ['Download', '크기'], ['Missed (of 40)', '놓침 (40개 중)'], ['Wrongly kept (of 40)', '잘못 담음 (40개 중)'], ['Per sentence', '한 문장']],
      rows: [
        [['Word rules only', '낱말 규칙만'], '-', '26', '2', '-'],
        ['qwen3.5:2b', '2.7GB', '6', '4', ['0.81 s', '0.81초']],
        ['qwen3:4b', '2.5GB', '1', '4', ['0.75 s', '0.75초']],
        ['qwen2.5:7b', '4.7GB', '1', '2', ['0.70 s', '0.70초']],
      ],
    },
    learned: [
      ['Rounds 1 (52 sentences) and 2 (58 sentences): no model passed. The models kept too much, often one-off requests such as "fix that typo".', '시험 1(52문장)과 2(58문장)에서는 통과한 모델이 없었습니다. 모델이 너무 많이 담았고, 그중 "오타 하나 고쳐줘" 같은 한 번짜리 부탁이 많았습니다.'],
      ['Filtering one-off requests with a rule first helped: wrongly kept dropped from 12 to 8 (qwen3:4b) and 15 to 5 (qwen3.5:2b) on the tuning sentences. With that, qwen2.5:7b passed for the first time in round 3.', '한 번짜리 부탁을 규칙으로 먼저 거르니 나아졌습니다. 고르기용 문장에서 잘못 담음이 qwen3:4b 12→8, qwen3.5:2b 15→5로 줄었고, 시험 3에서 qwen2.5:7b가 처음 기준을 넘었습니다.'],
      ['Asking the model a second time ("will this still matter later?") made it miss 14 to 25 of 54, so we dropped it.', '모델에게 "나중에도 남길 말인가"를 한 번 더 묻게 하니 54개 중 14~25개를 놓쳐서 버렸습니다.'],
      ['Loading a model takes 4 to 15 seconds the first time, so it would never run while the user is typing.', '모델을 처음 올리는 데 4~15초가 걸려, 사용자가 말하는 도중에는 부르지 않습니다.'],
      ['Results swung a lot with the instructions: the same 2b model missed 13 of 54 with English instructions and 51 of 54 with Korean ones.', '지시문에 따라 결과가 크게 달랐습니다. 같은 2b 모델이 영어 지시문으로는 54개 중 13개, 한국어 지시문으로는 51개를 놓쳤습니다.'],
    ],
    limits: [
      ['The sentences and the answers were all written by Claude, and some answers are debatable.', '예시 문장과 정답을 모두 Claude가 썼고, 정답이 애매한 문장도 있습니다.'],
      ['With 40 sentences on each side, a difference of one or two can be chance.', '한쪽이 40개뿐이라 한두 개 차이는 우연일 수 있습니다.'],
    ],
    note: [
      'llmw itself still calls no AI model. This test is about whether to offer a model as an option users turn on themselves.',
      'llmw는 지금도 AI 모델을 부르지 않습니다. 이 시험은 사용자가 직접 켜는 선택 기능으로 넣을지 보려는 것입니다.',
    ],
  },
  {
    id: 'dict-llm',
    date: '2026-12-23',
    status: 'open',
    title: ['Filling the search dictionary: rules or a small model?', '검색 사전 채우기: 규칙과 작은 모델 비교'],
    question: [
      'The search dictionary links words users say to the words the wiki uses. Does picking keywords and matching words need a model, or can rules do it?',
      '검색 사전은 사용자가 쓰는 말과 위키에 적힌 말을 이어 줍니다. 문서에서 키워드를 뽑고 같은 말을 짝짓는 데 모델이 필요할까요, 규칙으로 될까요?',
    ],
    how: [
      ['An invented wiki of 82 documents. For 14 of them we fixed 101 correct keywords before writing the extractor. Each method gives up to 8.', '직접 만든 예시 위키(문서 82개)를 썼습니다. 그중 14개 문서의 정답 키워드 101개를 추출기를 만들기 전에 정했고, 방식마다 8개까지 냅니다.'],
      ['Same word: given a missed search word and 12 words from the document opened next, pick the one that means the same.', '같은 말 고르기: 빗나간 검색어와, 그 뒤 연 문서의 낱말 12개를 주고 같은 뜻인 말 하나를 고릅니다.'],
    ],
    table: {
      head: [['Method', '방식'], ['Keywords (of 101)', '키워드 (101개 중)'], ['Same word (of 54)', '같은 말 (54개 중)'], ['Picked a word when there was none (of 70)', '같은 말이 없는데도 고름 (70개 중)'], ['Per document', '문서 하나']],
      rows: [
        [['Rules only', '규칙만'], '61', '15', ['not measured', '재지 않음'], ['0.003 s', '0.003초']],
        ['qwen3.5:0.8b (1.3GB)', '24', '21', '70', ['0.70 s', '0.70초']],
        ['qwen3.5:2b (2.7GB)', '24', '20', '69', ['1.31 s', '1.31초']],
        ['qwen3:4b (2.5GB)', '32', '21', '55', ['1.89 s', '1.89초']],
        ['qwen2.5:7b (4.7GB)', '44', '36', '63', ['2.47 s', '2.47초']],
      ],
    },
    learned: [
      ['Keywords do not need a model. The rules found the most and are fast enough to run any time.', '키워드 뽑기에는 모델이 필요 없습니다. 규칙이 가장 많이 맞혔고 언제 돌려도 될 만큼 빠릅니다.'],
      ['For matching words the 7b model was best, but it almost never says "none", so a user still has to confirm every pair.', '같은 말 짝짓기는 7b 모델이 가장 나았지만 같은 말이 없을 때 "없음"이라고 거의 하지 못해, 사용자가 짝마다 확인해야 합니다.'],
      ['Comparing how words sound helped only between English and Korean loanwords (messenger and 메신저): 41 to 43 of 70 in the top 5. A Korean word net found none of the 70.', '소리 비교는 영어와 한글 외래어 사이(messenger와 메신저)에서만 도움이 됐습니다: 70개 중 5위 안 41→43. 한국어 낱말망(WordNet)은 70개 중 하나도 맞히지 못했습니다.'],
      ['When a search misses, showing 40 words from the wiki\'s titles and headings (about 170 characters) included the right word 56 times out of 70.', '검색이 빗나갔을 때 위키의 제목·절 제목에서 뽑은 낱말 40개(약 170자)를 보여 주면 70개 중 56개에 정답이 들어 있었습니다.'],
    ],
    limits: [
      ['Measured again on 2026-12-24 with 384 documents written by three AIs, the rules got only 21.2% of the keywords. See the test above.', '2026-12-24에 세 AI가 쓴 문서 384개로 다시 재니 규칙은 키워드의 21.2%만 맞혔습니다. 위의 시험을 보세요.'],
      ['Claude wrote both the answers and the rules, which may favour the rules.', '정답과 규칙을 모두 Claude가 만들어 규칙에 유리할 수 있습니다.'],
      ['A keyword counts only if it matches exactly. A looser count, added after seeing the models\' answers, gives rules 68 and the models 37 to 58.', '키워드는 글자가 똑같을 때만 맞은 것으로 셌습니다. 모델의 답을 본 뒤 더한 느슨한 채점으로는 규칙 68, 모델 37~58입니다.'],
      ['One instruction per task, not tuned. Not measured on a real wiki.', '지시문은 일마다 하나만 썼고 다듬지 않았습니다. 실제 위키에서는 재지 않았습니다.'],
    ],
  },
  {
    id: 'team-search',
    date: '2026-12-23',
    status: 'server',
    title: ['Search for the team server', '팀용 서버 검색 방식 비교'],
    question: [
      'A team wiki holds far more documents and logs than a personal one. Which kind of search finds the right document most often?',
      '팀 위키는 개인 위키보다 문서와 작업 기록이 훨씬 많습니다. 어떤 검색이 정답 문서를 가장 잘 찾을까요?',
    ],
    how: [
      ['An invented equipment rental company: 117 documents (shared and 10 teams), plus 900 work logs and meeting notes that use the same words but hold no answers. 1,017 documents, 2,011 sections.', '지어낸 물건 대여 회사의 문서 117개(공용과 10개 팀)에, 같은 낱말을 쓰지만 답은 없는 작업 기록·회의록 900개를 더했습니다. 모두 1,017개, 2,011절입니다.'],
      ['147 questions with answers fixed before any run: exact wording, rephrased, mixed English, typos, changed decisions, past events, questions that need two documents, and 18 with no answer.', '질문 147개와 정답은 돌리기 전에 정했습니다. 문서에 쓴 말, 다른 말로 묻기, 영어 섞임, 오타, 바뀐 결정, 지난 일, 문서 두 개가 필요한 질문, 답 없는 질문 18개가 섞여 있습니다.'],
      ['Search models ran on a Mac (Apple M2 Pro, 32 GB).', '검색 모델은 Mac(Apple M2 Pro, 메모리 32GB)에서 돌렸습니다.'],
    ],
    table: {
      caption: ['129 questions that have an answer: share with the right document', '답이 있는 질문 129개: 정답 문서가 든 비율'],
      head: [['Method', '방식'], ['First', '1위'], ['Top 5', '5위 안']],
      rows: [
        [['llmw find today', '지금 llmw 찾기'], '10.9%', '10.9%'],
        [['llmw find today + dictionary', '지금 llmw 찾기 + 사전'], '11.6%', '11.6%'],
        [['llmw find, new ranking (mix, heading) + dictionary', 'llmw 찾기 새 순위(mix, heading) + 사전'], '29.5%', '37.2%'],
        [['Word search on morphemes (BM25)', '형태소 낱말 검색(BM25)'], '34.9%', '52.7%'],
        [['Two-letter pieces (BM25) + dictionary', '글자 두 개씩 검색(BM25) + 사전'], '38.8%', '55.8%'],
        [['Meaning search, bge-m3', '뜻으로 찾기, bge-m3'], '63.6%', '83.7%'],
        [['Meaning search, KURE-v1', '뜻으로 찾기, KURE-v1'], '65.9%', '84.5%'],
        [['KURE-v1, replaced documents moved down', 'KURE-v1, 대체된 문서 뒤로'], '70.5%', '84.5%'],
        [['The above + reranker (bge-reranker-v2-m3)', '위 + 순위 다시 매기기(bge-reranker-v2-m3)'], '71.3%', '86.8%'],
      ],
    },
    learned: [
      ['Searching by meaning was far ahead of every word search.', '뜻으로 찾기가 모든 낱말 검색보다 크게 앞섰습니다.'],
      ['Moving replaced documents down cut "old decision shown above the new one" from 8 of 17 times to 1.', '대체된 문서를 뒤로 보내니 옛 결정이 새 결정보다 위에 나온 일이 17번 중 8번에서 1번으로 줄었습니다.'],
      ['Showing 5 documents and 3 work logs separately put the right document in view 93.8% of the time, against 87.6% for 8 results in one list.', '문서 5개와 작업 기록 3개를 나눠 보이면 정답 문서가 보이는 비율이 93.8%, 한 줄로 8개를 보이면 87.6%였습니다.'],
      ['Not what we expected: giving word search and meaning search equal weight dropped first place from 65.9% to 56.6%. The reranker doubles memory, and its gain could not be told apart from chance.', '기대와 달랐던 것: 낱말 검색과 뜻 검색을 같은 무게로 합치니 1위가 65.9%에서 56.6%로 떨어졌습니다. 순위를 다시 매기는 모델은 메모리를 두 배 쓰는데, 더해 준 것이 우연과 가려지지 않았습니다.'],
      ['KURE-v1 on the Mac: 23.5 seconds to read all 2,011 sections, 10 ms per question, 2.29 GB of memory.', 'Mac에서 KURE-v1은 2,011절을 넣는 데 23.5초, 질문 하나에 10ms, 메모리 2.29GB를 썼습니다.'],
      ['Still missed by every method: some rephrased questions, an English-only technical phrase, and questions that need two documents.', '어떤 방식도 못 찾은 것: 다른 말로 물은 일부 질문, 영어로만 된 기술 용어, 문서 두 개가 필요한 질문.'],
    ],
    limits: [
      ['Claude wrote all the documents and questions. Real team writing is longer and messier.', '문서와 질문을 모두 Claude가 썼습니다. 실제 팀 글은 더 길고 어지럽습니다.'],
      ['The work logs follow templates, and the idea of showing them separately came after seeing the results, so its effect may look bigger than it is.', '작업 기록은 틀에 맞춰 만든 글이고, 나눠 보이기는 결과를 본 뒤에 떠올린 방법이라 효과가 크게 보일 수 있습니다.'],
      ['llmw find today looks for a few exact words, so conversational questions are hard for it. Asked with the document\'s own words, it found 13 of 18 in the top 5.', '지금 llmw 찾기는 낱말 몇 개로 찾는 도구라 말하듯 묻는 질문에 불리합니다. 문서에 쓴 말로 물으면 18개 중 13개를 5위 안에 찾았습니다.'],
      ['Not yet measured on a server without a GPU.', 'GPU 없는 서버에서는 아직 재지 않았습니다.'],
    ],
    note: [
      'The server edition will search by meaning, move replaced documents down, and show documents and work logs separately. Which model to use is not decided. llmw on your own computer is unchanged.',
      '서버 버전은 뜻으로 찾기, 대체된 문서 뒤로 보내기, 문서와 작업 기록 나눠 보이기로 갑니다. 어느 모델을 쓸지는 아직 정하지 않았습니다. 내 컴퓨터에서 쓰는 llmw의 검색은 그대로입니다.',
    ],
  },
  {
    id: 'embedding',
    date: '2026-12-22',
    status: 'review',
    title: ['Word embeddings for dictionary suggestions', '임베딩으로 같은 말 후보 고르기'],
    question: [
      'After a missed search, llmw suggests a dictionary pair from the document the AI opened next. Do word embeddings, which score how close two words are in meaning, pick the right word more often?',
      '검색이 빗나간 뒤 AI가 연 문서에서 llmw가 같은 말 후보를 고릅니다. 낱말의 뜻이 얼마나 가까운지 점수로 매기는 임베딩이 더 잘 고를까요?',
    ],
    how: [
      ['The invented wiki in the llmw repository (a messenger, a scheduler and an approval tool). 70 words that are not in the wiki, with answers fixed before the run, and 23 words that have no match at all.', 'llmw 저장소의 가상 예시 위키(메신저·스케줄·결재 도구)를 썼습니다. 위키에 없는 말 70개와 그 정답을 돌리기 전에 정했고, 같은 말이 아예 없는 말 23개도 넣었습니다.'],
      ['Two Korean embeddings that could be downloaded: Kiwi (93 MB) and floret vectors from spaCy (240 MB).', '받을 수 있었던 한국어 임베딩 두 개로 쟀습니다: Kiwi(93MB), spaCy의 floret 벡터(240MB).'],
    ],
    table: {
      caption: ['Picking the word from the opened document (65 words)', '연 문서 하나에서 같은 말 고르기 (65개)'],
      head: [['Method', '방법'], ['First', '1위'], ['Top 5', '5위 안']],
      rows: [
        [['Title words (the earlier way)', '제목 낱말 (이전 방식)'], '24', '29'],
        [['Most frequent words', '자주 나온 낱말'], '10', '32'],
        [['Shared letters, no model', '글자 겹침 (모델 없음)'], '18', '45'],
        ['Kiwi', '15', '36'],
        ['floret', '13', '29'],
        [['Both embeddings + frequency', '두 임베딩 + 자주 나온 순'], '26', '35'],
        [['Shared letters + both embeddings + frequency', '글자 겹침 + 두 임베딩 + 자주 나온 순'], '26', '44'],
      ],
    },
    learned: [
      ['Embeddings find related words, not the same word: for "대리 결재자" (deputy approver) the answer was "대결자", but Kiwi chose "결재자" (approver) with a score of 0.95.', '임베딩은 관련 있는 말을 찾을 뿐 같은 말을 가리지 못했습니다. "대리 결재자"의 정답은 "대결자"인데 "결재자"를 0.95점으로 골랐습니다.'],
      ['They did well on single-word synonyms (구입 and 구매, both "purchase").', '뜻이 같은 한 낱말은 잘 찾았습니다(구입 → 구매).'],
      ['Telling "there is no match" from the score was no better than a coin flip (AUC: Kiwi 0.49, floret 0.63, shared letters 0.52; 0.5 is a coin flip).', '점수로 "같은 말 없음"을 가리는 힘은 동전 던지기 수준이었습니다(AUC: Kiwi 0.49, floret 0.63, 글자 겹침 0.52. 0.5가 동전 던지기).'],
      ['With 5 suggestions on screen, shared letters without any model found the most. We chose that and left embeddings out. In the Go version, 44 of 63 landed in the 6 suggestions.', '후보를 5개 보여 줄 때는 모델 없는 글자 겹침이 가장 많이 맞혀, 임베딩 없이 글자 겹침으로 정했습니다. Go로 옮긴 코드에서는 63개 중 44개가 후보 6개 안에 들었습니다.'],
    ],
    limits: [
      ['Large multilingual models (multilingual-e5, bge-m3) could not be downloaded in the test environment and were not measured.', '큰 다국어 모델(multilingual-e5, bge-m3)은 시험 환경에서 받지 못해 재지 않았습니다.'],
      ['The "opened document" was the one where the answer appears most, which favours frequency and title words.', '정답 낱말이 가장 많이 나오는 문서를 연 것으로 쳐서, 자주 나온 순과 제목 낱말에 유리합니다.'],
      ['Small sample; the ways of combining were compared on the same words.', '표본이 작고, 합치는 방법도 같은 말들로 견줬습니다.'],
    ],
  },
  {
    id: 'dict-learn',
    date: '2026-12-22',
    status: 'review',
    title: ['Collecting dictionary suggestions from missed searches', '빗나간 검색에서 사전 후보 모으기'],
    question: [
      'If llmw pairs a missed search word with the document opened next, are the pairs worth adding to the dictionary?',
      '빗나간 검색어와 그 뒤 연 문서를 짝지으면, 사전에 더할 만한 후보가 모일까요?',
    ],
    how: [
      ['The 64 example questions of the invented wiki, each searched once and then counted as if the right document had been opened.', '예시 위키의 질문 64개를 하나씩 찾고, 정답 문서를 열었다고 치고 되돌려 보았습니다.'],
    ],
    table: {
      head: [['Rule', '규칙'], ['Suggestions collected', '모인 후보']],
      rows: [
        [['Pair every missed word', '빗나간 낱말을 모두 짝지음'], '16'],
        [['Leave out question words and endings', '물음 말과 조사만 다른 말을 뺌'], '5'],
      ],
    },
    learned: [
      ['Most of the first 16 were question words such as "how". Filtering those comes first.', '처음 16개는 대부분 "어떻게" 같은 물음 말이었습니다. 이런 말을 거르는 것이 먼저입니다.'],
      ['Most of the remaining 5 were still not real synonyms, so nothing goes into the dictionary until the user confirms it in the viewer.', '남은 5개도 대부분 진짜 같은 말이 아니라서, 사용자가 뷰어에서 확인해야만 사전에 들어갑니다.'],
    ],
    limits: [
      ['Replayed example questions, not real searches. How many suggestions pile up in daily use is not measured yet.', '진짜 검색이 아니라 만든 질문을 되돌린 것입니다. 실제로 쓰면서 얼마나 모이는지는 아직 재지 않았습니다.'],
    ],
  },
  {
    id: 'prompt-hook',
    date: '2026-12-22',
    status: 'review',
    title: ['Handing related plans to the AI as the user speaks', '말할 때마다 관련 기획 건네기'],
    question: [
      'Each time the user writes to the AI, can llmw hand over the related plans, and stay silent when nothing is clearly related?',
      '사용자가 AI에게 말할 때마다 관련 기획을 건네되, 관련이 약하면 아무것도 건네지 않을 수 있을까요?',
    ],
    how: [
      ['The invented wiki: 64 questions with a right answer, and 16 messages with none, such as "merge it" or a feature the wiki never mentions.', '예시 위키에서 정답이 있는 질문 64개와, "머지해줘"나 위키에 없는 기능처럼 답이 없는 말 16개로 쟀습니다.'],
    ],
    table: {
      head: [['', ''], ['Right document found (of 64)', '정답 찾음 (64개 중)'], ['In the top 3', '3위 안'], ['Handed over for a message with no answer (of 16)', '답 없는 말에 건넴 (16개 중)']],
      rows: [
        [['find, old default', 'find 옛 기본'], '37', '30', '0'],
        [['find, new ranking before the fix', 'find 새 순위, 고치기 전'], '60', '-', '11'],
        [['find, new ranking now', 'find 새 순위, 지금'], '53', '41', '0'],
        [['Input hook', '입력 훅'], '53', '-', '0'],
      ],
    },
    learned: [
      ['The first version of the new ranking found more but also handed over documents for 11 of the 16 messages with no answer. Requiring at least two matched words and 60% of the message fixed that.', '새 순위의 첫 판은 더 많이 찾았지만 답 없는 말 16개 중 11개에도 문서를 건넸습니다. 낱말 둘 이상, 말의 60% 이상이 맞아야 건네게 고쳐 0개가 됐습니다.'],
      ['The hook handed over 1.6 documents (about 385 bytes) on average, and stayed silent 7 times.', '입력 훅은 평균 문서 1.6개(약 385바이트)를 건넸고, 7번은 조용했습니다.'],
      ['Conversational messages are still weak: the hook found 4 of 9.', '말하듯 묻는 말은 아직 약합니다: 입력 훅이 9개 중 4개를 찾았습니다.'],
    ],
    limits: [
      ['The thresholds were tuned on the same test, and there are only 16 messages with no answer.', '문턱을 같은 시험으로 맞췄고, 답 없는 말이 16개뿐입니다.'],
    ],
  },
  {
    id: 'keep-rules',
    date: '2026-12-22',
    status: 'next',
    title: ['Collecting what to save with word rules', '낱말 규칙으로 저장할 말 모으기'],
    question: [
      'Can word rules alone spot decisions, preferences and corrections in what the user says, without catching ordinary chat?',
      '낱말 규칙만으로 사용자의 말에서 결정·취향·바로잡은 말을 골라내고, 평범한 말은 그냥 둘 수 있을까요?',
    ],
    how: [
      ['52 invented sentences the rules had never seen: 26 to keep and 26 to leave alone.', '규칙이 처음 보는 예시 문장 52개(담을 말 26, 그냥 둘 말 26)로 쟀습니다.'],
    ],
    table: {
      head: [['', ''], ['Missed (of 26)', '놓침 (26개 중)'], ['Wrongly kept (of 26)', '잘못 담음 (26개 중)']],
      rows: [[['Word rules', '낱말 규칙'], '13', '0']],
    },
    learned: [
      ['The rules never kept the wrong thing, but missed half. Kept sentences are only suggestions, and the user picks which become documents, so a miss costs more than a wrong catch.', '잘못 담은 것은 없지만 절반을 놓쳤습니다. 담긴 말은 후보일 뿐이고 문서로 만들지는 사용자가 고르므로, 놓치는 쪽이 더 아쉽습니다.'],
      ['That is why the AI is also told to add what the rules missed, and why the small-model test above followed.', '그래서 놓친 말은 AI가 더하도록 알리고, 위의 작은 모델 시험으로 이어졌습니다.'],
    ],
    limits: [
      ['How many missed sentences the AI adds at the end of a session is not measured yet.', '세션을 마칠 때 AI가 놓친 말을 얼마나 더하는지는 아직 재지 않았습니다.'],
    ],
  },
  {
    id: 'search-bench',
    date: '2026-12-14',
    status: 'review',
    title: ['Comparing ways to rank search results', '검색 순위 방식 비교'],
    question: [
      'Users rarely use the exact words written in a document. Which ranking finds the right line most often, and how much does the dictionary help?',
      '사용자는 문서에 적힌 말 그대로 묻지 않는 일이 많습니다. 어떤 순위 방식이 정답 줄을 가장 잘 찾고, 사전은 얼마나 도움이 될까요?',
    ],
    how: [
      ['From this test on we only use invented data: a wiki for an imaginary company\'s messenger, scheduler and approval tool, 78 documents that call the same things by different names.', '이 시험부터는 직접 만든 데이터만 씁니다. 가상 회사의 메신저·스케줄·결재 도구 위키로, 같은 대상을 도구마다 다르게 부르는 문서 78개입니다.'],
      ['64 questions with the right line fixed in advance: exact wording, synonyms, another tool\'s name for it, replaced documents, words only in headings, and conversational questions.', '정답 줄을 미리 정한 질문 64개: 문서에 쓴 말, 다른 말, 다른 도구가 부르는 이름, 대체된 문서, 절 제목에만 있는 말, 말하듯 묻기.'],
    ],
    table: {
      head: [['Method', '방식'], ['Found (of 64)', '찾음 (64개 중)'], ['In the top 3', '3위 안'], ['No result at all', '결과 없음'], ['Output per search', '검색 한 번 출력']],
      rows: [
        [['Default, no dictionary', '기본, 사전 끔'], '23', '19', '32', ['250 bytes', '250바이트']],
        [['Default + dictionary', '기본 + 사전'], '37', '30', '14', ['436 bytes', '436바이트']],
        ['mix', '49', '38', '0', ['618 bytes', '618바이트']],
        ['heading', '50', '39', '11', ['490 bytes', '490바이트']],
        ['mix + heading', '60', '45', '0', ['636 bytes', '636바이트']],
      ],
    },
    learned: [
      ['The dictionary alone took found answers from 23 to 37 and empty results from 32 to 14.', '사전만으로 찾은 수가 23→37, 결과 없음이 32→14가 됐습니다.'],
      ['mix (full matches first, a few partial ones only when there are none) plus heading (count words in section titles) never came back empty. Output grew about 45%, but the AI no longer has to search again after an empty result.', 'mix(낱말을 다 덮은 줄 먼저, 없을 때만 일부 맞은 줄 몇 개)와 heading(절 제목의 낱말도 셈)을 함께 쓰면 결과가 빈 적이 없었습니다. 출력은 약 45% 늘지만 빈 결과 뒤에 다시 찾는 일이 사라집니다.'],
      ['Later (see "Handing related plans") we found this version also matched unrelated messages, and made it stricter: 53 found, 0 wrong.', '나중에(위 "말할 때마다 관련 기획 건네기") 이 판이 관계없는 말에도 걸리는 것을 알고 더 엄격하게 고쳤습니다: 53개 찾음, 잘못 건넴 0.'],
    ],
    limits: [
      ['Claude wrote the wiki and the questions.', '예시 위키와 질문을 Claude가 썼습니다.'],
    ],
    note: [
      'The test itself is in the llmw repository. Making mix + heading the default is part of the change under review.',
      '시험은 llmw 저장소에 들어 있습니다. mix + heading을 기본으로 바꾸는 것은 검토 중인 변경에 들어 있습니다.',
    ],
  },
  {
    id: 'concurrency',
    date: '2026-12-13',
    status: 'released',
    title: ['Several AIs writing to one wiki at once', '여러 AI가 한 위키에 동시에 쓰기'],
    question: [
      'Users often run more than one AI tool at a time. What happens when they all write to the wiki together?',
      '사용자는 AI 도구를 여럿 함께 쓰는 일이 많습니다. 모두가 한꺼번에 위키에 쓰면 어떻게 될까요?',
    ],
    how: [
      ['Many llmw processes started at the same moment on a throwaway wiki, never the real one.', '버려도 되는 임시 위키에서 llmw를 여러 개 동시에 돌렸습니다. 실제 위키는 건드리지 않았습니다.'],
    ],
    table: {
      caption: ['Before the fix', '고치기 전'],
      head: [['Test', '시험'], ['Result', '결과']],
      rows: [
        [['20 new decisions at once', '새 결정 20개 동시에 만들기'], ['Only 6 created; one reported success but was overwritten', '6개만 생김. 하나는 성공이라 알렸지만 덮어써져 사라짐']],
        [['10 edits to one document at once', '한 문서를 10개가 동시에 고치기'], ['All reported success; only 4 remained', '모두 성공이라 알렸는데 4개만 남음']],
        [['Approved edits to finished documents', '끝맺은 문서를 허락받고 고치기'], ['42 successes, only 30 history entries', '성공 42번, 변경 이력은 30개만 남음']],
        [['Reading while others write (136 reads)', '쓰는 중에 읽기 (136번)'], ['15 times "not found" from half-written files', '15번 "없음" (반쯤 쓴 파일을 읽음)']],
        [['4 MCP servers creating 20 documents', 'MCP 서버 4개로 문서 20개 만들기'], ['17 succeeded, 3 errors', '17개 성공, 3개 오류']],
      ],
    },
    learned: [
      ['A reader that sees "not found" may tell the AI the plan does not exist, and the AI may write it again.', '"없음"을 본 AI는 기획이 없다고 여기고 새로 쓸 수 있습니다.'],
      ['The fix: one write lock per wiki, held by the operating system so it is released even if a process dies, and every file written to a temporary file first and then swapped in. Reads are never locked.', '고친 방법: 위키마다 쓰기 잠금 하나(프로세스가 죽어도 운영체제가 풀어 줌), 모든 파일은 임시 파일에 쓴 뒤 바꿔치기. 읽기는 잠그지 않습니다.'],
      ['After the fix, the same MCP test created 20 of 20, on Linux, macOS and Windows.', '고친 뒤 같은 MCP 시험은 20개 모두 생겼습니다(Linux·macOS·Windows).'],
    ],
    limits: [
      ['A wiki in a folder synced across computers (iCloud, Dropbox) is not covered: the lock works within one computer.', '여러 컴퓨터가 동기화하는 폴더(iCloud, Dropbox)의 위키는 다루지 않습니다. 잠금은 한 컴퓨터 안에서만 통합니다.'],
    ],
  },
  {
    id: 'savings',
    date: '2026-12-13',
    status: 'released',
    title: ['Measuring token savings on your own wiki', '내 위키에서 줄어드는 토큰 재기'],
    question: [
      'How much less does an AI read with llmw than with plain file search? And can users check that on their own wiki without spending tokens?',
      'llmw를 쓰면 파일을 직접 찾을 때보다 AI가 얼마나 덜 읽을까요? 사용자가 토큰을 쓰지 않고 자기 위키로 확인할 수 있을까요?',
    ],
    how: [
      ['`llmw savings` picks 20 questions from the wiki and replays both ways without any AI: search plus reading 40 lines per file, against llmw find and show.', '`llmw savings`가 위키에서 질문 20개를 뽑고, AI 없이 두 방식을 재현합니다: 검색 + 파일 40줄씩 읽기, 그리고 llmw find·show.'],
      ['Measured on the developer\'s own wiki, in four parts.', '개발자가 실제로 쓰는 위키의 네 범위에서 쟀습니다.'],
    ],
    table: {
      head: [['', ''], ['Tokens read', '읽은 토큰'], ['Answer reached (of 20)', '답에 닿음 (20개 중)']],
      rows: [
        [['Replay, four parts of the wiki', '재현, 위키 네 범위'], ['51% to 71% fewer', '51~71% 줄음'], ['14–20 → 20', '14~20 → 20']],
        [['Real AI agent, 5 questions', '실제 AI 에이전트, 질문 5개'], ['21.7 KB → 11.0 KB, about 50% fewer', '21.7KB → 11.0KB, 약 50% 줄음'], ['5 → 5', '5 → 5']],
      ],
    },
    learned: [
      ['The replay assumes the AI searches with the exact words, so it reads higher than a real agent. `llmw savings` says so and calls its number an estimate.', '재현은 AI가 정확한 낱말로 찾는다고 보므로 실제 에이전트보다 높게 나옵니다. `llmw savings`도 이 숫자를 가늠으로 보라고 알립니다.'],
    ],
    limits: [
      ['The fixed part of a session (system instructions, tool descriptions) is not counted; llmw does not change it.', '세션마다 고정으로 드는 몫(시스템 지침·도구 설명)은 세지 않았습니다. llmw가 줄이지 못하는 부분입니다.'],
      ['This test used the developer\'s real wiki. We now use invented data only, and none of its contents are shown here.', '이 시험은 개발자가 실제로 쓰는 위키로 했습니다. 지금은 직접 만든 데이터만 쓰고, 그 내용은 여기 싣지 않습니다.'],
    ],
  },
  {
    id: 'import',
    date: '2026-12-13',
    status: 'released',
    title: ['Importing existing documents without losing lines', '기존 문서를 줄 하나 잃지 않고 가져오기'],
    question: [
      'An empty wiki saves nothing. Can `llmw import` bring in existing Markdown docs without dropping or changing anything?',
      '빈 위키로는 아무것도 줄지 않습니다. `llmw import`가 이미 쓰던 Markdown 문서를 빠짐없이, 바꾸지 않고 가져올까요?',
    ],
    how: [
      ['Imported an existing docs folder into a throwaway wiki and compared every line.', '이미 있던 docs 폴더를 임시 위키로 가져와 줄마다 대조했습니다.'],
    ],
    table: {
      head: [['Documents', '문서'], ['Lines compared', '대조한 줄'], ['Lines missing', '빠진 줄'], ['Originals changed', '원본 바뀜']],
      rows: [['78', '8,409', '0', ['No', '없음']]],
    },
    learned: [
      ['Copying lines as they are and checking by line count is what made this safe. Front matter from the original is kept in a code block so no line is lost.', '원문을 요약하지 않고 줄 그대로 옮기고 줄 수로 대조한 것이 안전하게 만든 이유입니다. 원래 머리말도 코드 블록으로 남겨 줄이 빠지지 않습니다.'],
    ],
    limits: [
      ['Run on the developer\'s own docs, before the invented-data rule.', '직접 만든 데이터 규칙 전에, 개발자의 실제 문서로 했습니다.'],
    ],
  },
  {
    id: 'early-tokens',
    date: '2026-12-12',
    status: 'released',
    title: ['The first token tests, and why they failed', '처음 토큰 시험과 실패한 까닭'],
    question: [
      'Does an AI really read less with a wiki?',
      '위키가 있으면 AI가 정말 덜 읽을까요?',
    ],
    how: [
      ['Fresh AI agents answered the same questions with and without the wiki, and we counted what they read.', '새로 띄운 AI 에이전트가 위키가 있을 때와 없을 때 같은 질문에 답하게 하고, 읽은 양을 셌습니다.'],
    ],
    table: {
      head: [['Try', '시도'], ['Result', '결과']],
      rows: [
        [['An empty project', '빈 프로젝트'], ['No savings; about 5,200 characters more per session', '절감 없음. 세션마다 약 5,200자를 더 읽음']],
        [['First comparison with existing docs', '기존 문서와 첫 비교'], ['No difference: 61.7k vs 60.6k tokens, and more lookups with the wiki', '차이 없음: 61.7k 대 60.6k 토큰, 조회는 위키 쪽이 더 많음']],
        [['After find returned matching lines from the body', 'find가 본문의 맞는 줄을 돌려준 뒤'], ['21.7 KB → 11.0 KB read, 4–6 → 3–4 lookups, 5 of 5 correct', '읽은 양 21.7KB → 11.0KB, 조회 4~6번 → 3~4번, 5개 모두 정답']],
      ],
    },
    learned: [
      ['Savings come from search handing back the one line that answers, not from search speed.', '토큰은 검색 속도가 아니라, 검색이 답 한 줄을 돌려주는가가 정합니다.'],
      ['A wiki only helps once plans have piled up in it. That is why `llmw import` and `llmw savings` came next.', '위키는 기획이 쌓여야 효과가 납니다. 그래서 다음으로 `llmw import`와 `llmw savings`를 만들었습니다.'],
    ],
    limits: [
      ['Run on the developer\'s own planning documents with only a few questions. We now use invented data only.', '개발자의 실제 기획 문서로, 적은 질문으로 했습니다. 지금은 직접 만든 데이터만 씁니다.'],
    ],
  },
];
