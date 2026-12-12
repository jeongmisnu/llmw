import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { LangProvider } from './i18n.jsx';
import Layout from './Layout.jsx';
import './style.css';

/** Renders one page of the site inside the shared header and footer. */
export default function mount(page, title, Page) {
  createRoot(document.getElementById('root')).render(
    <StrictMode>
      <LangProvider title={title}>
        <Layout page={page}><Page /></Layout>
      </LangProvider>
    </StrictMode>,
  );
}
