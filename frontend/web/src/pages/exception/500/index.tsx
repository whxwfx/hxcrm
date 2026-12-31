import { getIntl } from '@umijs/max';
import { Button, Card, Result } from 'antd';
import React from 'react';

const Exception500: React.FC = () => {
  const intl = getIntl();
  return (
    <Card variant="borderless">
      <Result
        status="500"
        title="500"
        subTitle={intl.formatMessage({ id: 'pages.500.subTitle' })}
        extra={
          <Button type="primary" href="/">
            {intl.formatMessage({ id: 'pages.500.buttonText' })}
          </Button>
        }
      />
    </Card>
  );
};

export default Exception500;
