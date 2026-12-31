import { App } from 'antd';
import { useEffect } from 'react';
import { bindFeedback } from '@/utils/feedback';

export function FeedbackBinder() {
  const api = App.useApp();
  useEffect(() => {
    bindFeedback(api);
  }, [api]);
  return null;
}
