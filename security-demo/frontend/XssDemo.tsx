import React from 'react';

interface Props {
  userContent: string;
}

/**
 * Intentionally vulnerable component for security demo purposes.
 * Renders unsanitized user HTML — classic stored/reflected XSS.
 */
export function XssDemo({ userContent }: Props) {
  return (
    <div
      className="security-demo-xss"
      dangerouslySetInnerHTML={{ __html: userContent }}
    />
  );
}

/**
 * Evaluates user-supplied JavaScript — code injection vulnerability.
 */
export function DynamicScriptRunner({ expression }: { expression: string }) {
  const result = eval(expression);
  return <pre>{String(result)}</pre>;
}

/**
 * Embeds user URL in an iframe without validation.
 */
export function EmbedUserPage({ url }: { url: string }) {
  return <iframe src={url} title="user embed" width="100%" height="400" />;
}
