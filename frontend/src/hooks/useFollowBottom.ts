import { useEffect, useLayoutEffect, useRef } from 'react';
import type { RefObject } from 'react';

// Quanto falta rolar até o fim de `el`; negativo quando ele já está acima do fim da janela.
const gap = (el: HTMLElement | null) => (el?.getBoundingClientRect().bottom ?? 0) - window.innerHeight;

/**
 * Quando o conteúdo do chat muda (`turn` ou `answer`), mantém o fim de `end` à vista se o usuário estava lá.
 * Mede o elemento, não a página: a lista de conversas pode ser mais alta que a conversa.
 * Rolar para cima solta. Retorna a função a chamar no envio, para registrar onde o usuário está.
 */
export function useFollowBottom(end: RefObject<HTMLElement | null>, key: string | null, turn: unknown, answer: unknown) {
  const stuck = useRef(false);
  const lastKey = useRef(key);

  useEffect(() => {
    let last = window.scrollY;
    const onScroll = () => {
      const left = gap(end.current);
      if (left < 2) stuck.current = true;
      else if (window.scrollY < last) stuck.current = false;
      else if (left < 80) stuck.current = true;
      last = window.scrollY;
    };
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, [end]);

  // Rolagem instantânea. Trocar de conversa não é conteúdo novo, salvo quando a resposta de uma conversa nova chega junto com a URL dela.
  useLayoutEffect(() => {
    const moved = lastKey.current !== key;
    lastKey.current = key;
    // Só rola para baixo: conversa curta ou fim já visível não faz a tela pular.
    const left = gap(end.current);
    if ((moved ? answer : turn || answer) && stuck.current && left > 0) document.documentElement.scrollTop += left;
  }, [key, turn, answer, end]);

  return () => {
    stuck.current = gap(end.current) < 80;
  };
}
