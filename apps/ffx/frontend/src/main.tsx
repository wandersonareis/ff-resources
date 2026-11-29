import { createRoot } from 'react-dom/client';
import './app/fonts.css';
import './app/globals.css';
import { ApiProvider } from '@ff-resources/ui/api/ApiProvider';
import { setCurrentApi } from '@ff-resources/ui/api/registry';
import { installFrontendObservability } from '@ff-resources/ui/app/observability';
import { setAfterSaveHook } from '@/lib/ffx/save-all';
import { invalidateVbfCache } from '@/lib/ffx/vbf';
import { App } from './App';
import { ffxApi } from './api';
import { Providers } from './components/providers';

// Registro para os módulos fora do React (stores/loaders).
setCurrentApi(ffxApi);
installFrontendObservability();
setAfterSaveHook(invalidateVbfCache);

const root = document.getElementById('root');
if (!root) {
  throw new Error('elemento #root não encontrado');
}

createRoot(root).render(
  <Providers>
    <ApiProvider api={ffxApi}>
      <App />
    </ApiProvider>
  </Providers>,
);
