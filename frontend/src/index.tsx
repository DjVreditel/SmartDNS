import { createRoot } from 'react-dom/client';
import { applyPreferences } from 'shared/helpers/preferences';
import { backend } from 'shared/services/backend';
import App from './App';
import './index.css';

const root = document.getElementById('root');

const preferences = await backend.Preferences();

applyPreferences(preferences);

if (root) createRoot(root).render(<App initial={preferences} />);
