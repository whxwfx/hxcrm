import type { Rule } from 'antd/es/form';

// 与 internal/controller/restapi/v1/request/constraints.go 同一条表达式。
export const roleCode = /^[a-z][a-z0-9_-]{1,40}$/;
export const permObject = /^[a-z0-9_.:*-]{1,100}$/;
export const permAction = /^[a-z0-9_*-]{1,50}$/;
export const resourceKey = /^[a-z0-9_.:-]{1,60}$/;
export const fieldName = /^(\*|[A-Za-z0-9_]+(\.[A-Za-z0-9_]+)*)$/;

export const maxPageSize = 100;
export const passwordMin = 12;
export const passwordMax = 128;

type FormatMessage = (descriptor: {
  id: string;
  defaultMessage: string;
}) => string;

function pattern(re: RegExp, message: string): Rule {
  return { pattern: re, message };
}

export function roleCodeRules(formatMessage: FormatMessage): Rule[] {
  return [
    { required: true },
    pattern(
      roleCode,
      formatMessage({
        id: 'pages.api.roleCode.rule',
        defaultMessage:
          '以小写字母开头，后面只含小写字母、数字、下划线或连字符，总长 2 到 41 位',
      }),
    ),
  ];
}

export function nameRules(): Rule[] {
  return [{ required: true, max: 100 }];
}

export function descriptionRules(): Rule[] {
  return [{ max: 200 }];
}

export function permObjectRules(formatMessage: FormatMessage): Rule[] {
  return [
    { required: true },
    pattern(
      permObject,
      formatMessage({
        id: 'pages.api.permObject.rule',
        defaultMessage:
          '只含小写字母、数字、下划线、点、冒号、星号或连字符，最长 100 位',
      }),
    ),
  ];
}

export function permActionRules(formatMessage: FormatMessage): Rule[] {
  return [
    { required: true },
    pattern(
      permAction,
      formatMessage({
        id: 'pages.api.permAction.rule',
        defaultMessage: '只含小写字母、数字、下划线、星号或连字符，最长 50 位',
      }),
    ),
  ];
}

export function resourceKeyRules(formatMessage: FormatMessage): Rule[] {
  return [
    { required: true },
    pattern(
      resourceKey,
      formatMessage({
        id: 'pages.api.resourceKey.rule',
        defaultMessage:
          '只含小写字母、数字、下划线、点、冒号或连字符，最长 60 位',
      }),
    ),
  ];
}

export function fieldNameRules(formatMessage: FormatMessage): Rule[] {
  return [
    { required: true, max: 100 },
    pattern(
      fieldName,
      formatMessage({
        id: 'pages.api.fieldName.rule',
        defaultMessage: '使用 *，或由字母、数字、下划线组成，层级之间用点分隔',
      }),
    ),
  ];
}

export function newPasswordRules(formatMessage: FormatMessage): Rule[] {
  return [
    { required: true },
    {
      min: passwordMin,
      max: passwordMax,
      message: formatMessage({
        id: 'pages.api.password.range',
        defaultMessage: '密码长度为 12 到 128 位',
      }),
    },
  ];
}
