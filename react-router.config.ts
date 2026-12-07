import { defineLobeDocsReactRouterConfig } from '@lobehub/docs-kit/react-router-config';

export default defineLobeDocsReactRouterConfig({
  basename: process.env.COGO_BASE_PATH || '/',
});
