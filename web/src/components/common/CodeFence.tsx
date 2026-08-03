import { Highlight } from 'prism-react-renderer'

import { codeTheme, prismLanguage } from '@/lib/codeTheme'

export function CodeFence({ code, language }: { code: string; language?: string }) {
  return (
    <Highlight code={code.replace(/\n$/, '')} language={prismLanguage(language)} theme={codeTheme}>
      {({ tokens, getLineProps, getTokenProps }) => (
        <>
          {tokens.map((line, index) => (
            <div key={index} {...getLineProps({ line })}>
              {line.map((token, key) => (
                <span key={key} {...getTokenProps({ token })} />
              ))}
            </div>
          ))}
        </>
      )}
    </Highlight>
  )
}
