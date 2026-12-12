import { Term, C, H, G } from './ui.jsx';

/** Real `llmw context` output from the example wiki in the llmw repository (first lines shortened). */
export function ContextSample() {
  return (
    <Term>
      <C>$</C> llmw context{'\n'}
      <C># llmw context · wiki example · scope myapp · about 251 tokens</C>{'\n'}
      ...{'\n\n'}
      <H>## confirmed decisions (do not redesign)</H>{'\n'}
      - <G>ADR-0001</G> Log in with an email link{'\n'}
      {'  '}— email magic links instead of passwords{'\n\n'}
      <H>## not doing (do not propose again)</H>{'\n'}
      - ADR-0001: Passwords — storing, resetting and handling{'\n'}
      {'  '}leaks costs too much / Social login only — locks out{'\n'}
      {'  '}users without such an account{'\n\n'}
      <H>## open questions</H>{'\n'}
      - Q-0001 [open] How long should a link stay valid?
    </Term>
  );
}
