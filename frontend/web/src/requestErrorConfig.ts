import type { RequestOptions } from '@@/plugin-request/request';
import type { RequestConfig } from '@umijs/max';
import { getIntl, getLocale } from '@umijs/max';
import { feedback } from '@/utils/feedback';

interface BizBody {
  code?: number;
  message?: string;
  data?: unknown;
}

function acceptLanguage() {
  const locale = getLocale();
  return locale.toLowerCase().startsWith('zh') ? 'zh' : 'en';
}

export const errorConfig: RequestConfig = {
  errorConfig: {
    errorThrower: (res) => {
      const body = res as BizBody;
      if (typeof body?.code === 'number' && body.code !== 200) {
        const error: any = new Error(body.message || 'request failed');
        error.name = 'BizError';
        error.info = body;
        throw error;
      }
    },
    errorHandler: (error: any, opts: any) => {
      if (error.response?.status === 401 || opts?.skipErrorHandler) throw error;
      if (error.name === 'BizError') {
        feedback.error(error.info?.message || error.message);
        return;
      }
      feedback.error(
        error.response?.data?.message ||
          error.message ||
          getIntl().formatMessage({
            id: 'pages.request.failed',
            defaultMessage: '请求失败',
          }),
      );
    },
  },
  requestInterceptors: [
    (config: RequestOptions) => {
      const headers = {
        ...(config.headers || {}),
        'Accept-Language': acceptLanguage(),
        'X-CRM-Request': '1',
      };
      return { ...config, headers };
    },
  ],
};
