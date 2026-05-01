'use client';

import React, { useState, useEffect, useCallback } from 'react';
import { Card, Alert, Space, Tag, Collapse, Typography, Button } from 'antd';
import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  WarningOutlined,
  InfoCircleOutlined,
  BulbOutlined,
} from '@ant-design/icons';
import { validateWorkflowYAML, getSuggestions, formatValidationMessage, ValidationError } from '@/utils/yamlValidator';
import { debounce } from 'lodash';

const { Text, Paragraph } = Typography;
const { Panel } = Collapse;

interface YAMLEditorProps {
  value: string;
  onChange?: (value: string) => void;
  height?: number;
  showValidation?: boolean;
  autoValidate?: boolean;
}

const YAMLEditor: React.FC<YAMLEditorProps> = ({
  value,
  onChange,
  height = 500,
  showValidation = true,
  autoValidate = true,
}) => {
  const [yamlContent, setYamlContent] = useState(value);
  const [validationResult, setValidationResult] = useState<any>(null);
  const [suggestions, setSuggestions] = useState<ValidationError[]>([]);
  const [validating, setValidating] = useState(false);

  // Debounced validation
  const debouncedValidate = useCallback(
    debounce((content: string) => {
      if (!autoValidate) return;

      setValidating(true);
      const result = validateWorkflowYAML(content);
      setValidationResult(result);

      if (result.valid && result.parsed) {
        const hints = getSuggestions(result.parsed);
        setSuggestions(hints);
      } else {
        setSuggestions([]);
      }

      setValidating(false);
    }, 500),
    [autoValidate]
  );

  useEffect(() => {
    if (yamlContent) {
      debouncedValidate(yamlContent);
    }
  }, [yamlContent, debouncedValidate]);

  const handleChange = (e: React.ChangeEvent<HTMLTextAreaElement>) => {
    const newValue = e.target.value;
    setYamlContent(newValue);
    onChange?.(newValue);
  };

  const getStatusIcon = () => {
    if (!validationResult) return null;

    if (validationResult.valid) {
      return <CheckCircleOutlined style={{ color: '#52c41a', fontSize: 20 }} />;
    } else {
      return <CloseCircleOutlined style={{ color: '#ff4d4f', fontSize: 20 }} />;
    }
  };

  const getStatusText = () => {
    if (!validationResult) return 'Validating...';

    if (validating) return 'Validating...';

    if (validationResult.valid) {
      return 'Valid workflow definition';
    } else {
      return `${validationResult.errors.length} error(s) found`;
    }
  };

  return (
    <div>
      {/* Status Bar */}
      {showValidation && validationResult && (
        <Alert
          type={validationResult.valid ? 'success' : 'error'}
          message={
            <Space>
              {getStatusIcon()}
              <Text strong>{getStatusText()}</Text>
              {validationResult.warnings.length > 0 && (
                <>
                  <WarningOutlined style={{ color: '#faad14' }} />
                  <Text>{validationResult.warnings.length} warning(s)</Text>
                </>
              )}
              {suggestions.length > 0 && (
                <>
                  <BulbOutlined style={{ color: '#1890ff' }} />
                  <Text>{suggestions.length} suggestion(s)</Text>
                </>
              )}
            </Space>
          }
          style={{ marginBottom: 16 }}
          showIcon={false}
        />
      )}

      {/* YAML Editor */}
      <Card>
        <textarea
          value={yamlContent}
          onChange={handleChange}
          style={{
            width: '100%',
            height: height,
            fontFamily: 'Monaco, Consolas, "Courier New", monospace',
            fontSize: 14,
            padding: 16,
            border: validationResult?.valid === false ? '2px solid #ff4d4f' : '1px solid #d9d9d9',
            borderRadius: 4,
            resize: 'vertical',
          }}
          placeholder="# Paste your Argo Workflow YAML here&#10;apiVersion: argoproj.io/v1alpha1&#10;kind: Workflow&#10;..."
        />
      </Card>

      {/* Validation Messages */}
      {showValidation && validationResult && (
        <div style={{ marginTop: 16 }}>
          <Collapse>
            {/* Errors */}
            {validationResult.errors.length > 0 && (
              <Panel
                header={
                  <Space>
                    <CloseCircleOutlined style={{ color: '#ff4d4f' }} />
                    <Text strong>
                      {validationResult.errors.length} Error{validationResult.errors.length > 1 ? 's' : ''}
                    </Text>
                  </Space>
                }
                key="errors"
              >
                <Space direction="vertical" style={{ width: '100%' }}>
                  {validationResult.errors.map((error: ValidationError, index: number) => (
                    <Alert
                      key={index}
                      type="error"
                      message={formatValidationMessage(error)}
                      showIcon
                    />
                  ))}
                </Space>
              </Panel>
            )}

            {/* Warnings */}
            {validationResult.warnings.length > 0 && (
              <Panel
                header={
                  <Space>
                    <WarningOutlined style={{ color: '#faad14' }} />
                    <Text strong>
                      {validationResult.warnings.length} Warning{validationResult.warnings.length > 1 ? 's' : ''}
                    </Text>
                  </Space>
                }
                key="warnings"
              >
                <Space direction="vertical" style={{ width: '100%' }}>
                  {validationResult.warnings.map((warning: ValidationError, index: number) => (
                    <Alert
                      key={index}
                      type="warning"
                      message={formatValidationMessage(warning)}
                      showIcon
                    />
                  ))}
                </Space>
              </Panel>
            )}

            {/* Suggestions */}
            {suggestions.length > 0 && (
              <Panel
                header={
                  <Space>
                    <BulbOutlined style={{ color: '#1890ff' }} />
                    <Text strong>
                      {suggestions.length} Suggestion{suggestions.length > 1 ? 's' : ''}
                    </Text>
                  </Space>
                }
                key="suggestions"
              >
                <Space direction="vertical" style={{ width: '100%' }}>
                  {suggestions.map((suggestion: ValidationError, index: number) => (
                    <Alert
                      key={index}
                      type="info"
                      message={formatValidationMessage(suggestion)}
                      showIcon
                    />
                  ))}
                </Space>
              </Panel>
            )}
          </Collapse>
        </div>
      )}
    </div>
  );
};

export default YAMLEditor;
