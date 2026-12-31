import type { MessageInstance } from 'antd/es/message/interface';
import type { NotificationInstance } from 'antd/es/notification/interface';
import { message, notification } from 'antd';

let messageApi: MessageInstance | typeof message = message;
let notificationApi: NotificationInstance | typeof notification = notification;

export function bindFeedback(api: {
  message: MessageInstance;
  notification: NotificationInstance;
}) {
  messageApi = api.message;
  notificationApi = api.notification;
}

export const feedback = {
  warning(text?: string) {
    return messageApi.warning(text);
  },
  error(text?: string) {
    return messageApi.error(text);
  },
  notify(title: string, description?: string) {
    return notificationApi.open({ title, description });
  },
};
