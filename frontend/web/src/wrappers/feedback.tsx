import { Outlet } from '@umijs/max';
import { FeedbackBinder } from '@/components';

export default function FeedbackWrapper() {
  return (
    <>
      <FeedbackBinder />
      <Outlet />
    </>
  );
}
