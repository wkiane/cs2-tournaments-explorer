import ReactMarkdown from 'react-markdown';
import type { Components, Options } from 'react-markdown';
import remarkGfm from 'remark-gfm';
import remarkBreaks from '../utils/remarkBreaks';
import MarkdownCodeBlock from './MarkdownCodeBlock';
import MarkdownImage from './MarkdownImage';
import MarkdownLink from './MarkdownLink';
import MarkdownTable from './MarkdownTable';

type MarkdownProps = { children: string };

// singleTilde desligado: "~500 ... ~600" é aproximação, não texto riscado.
const plugins: Options['remarkPlugins'] = [[remarkGfm, { singleTilde: false }], remarkBreaks];

const components: Components = {
  a: MarkdownLink,
  img: MarkdownImage,
  pre: MarkdownCodeBlock,
  table: MarkdownTable,
  // A página já tem o h1: os títulos do modelo começam no h3.
  h1: 'h3',
  h2: 'h3',
  h3: 'h4',
  h4: 'h4',
  h5: 'h4',
  h6: 'h4',
};

const styles = [
  '[&>*+*]:mt-3',
  '[&_h3]:font-display [&_h3]:text-xl [&_h3]:font-bold [&_h4]:font-display [&_h4]:text-lg [&_h4]:font-bold',
  '[&_ul]:list-disc [&_ul]:pl-5 [&_ol]:list-decimal [&_ol]:pl-6 [&_li]:mt-1 [&_li]:marker:text-gold [&_li>p+p]:mt-2',
  '[&_blockquote]:border-l-2 [&_blockquote]:border-gold [&_blockquote]:pl-3 [&_blockquote]:text-mist',
  '[&_:not(pre)>code]:bg-arena [&_:not(pre)>code]:px-1 [&_code]:text-sm',
  '[&_hr]:border-line',
].join(' ');

// Conteúdo não confiável: sem rehype-raw (HTML cru vira texto) e com o filtro de URL padrão.
export default function Markdown({ children }: MarkdownProps) {
  return (
    <div className={styles}>
      <ReactMarkdown remarkPlugins={plugins} components={components}>
        {children}
      </ReactMarkdown>
    </div>
  );
}
