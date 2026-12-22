import { useEffect, useLayoutEffect, useRef } from 'react';

const gap = () => {
  const el = document.documentElement;
  return el.scrollHeight - el.scrollTop - window.innerHeight;
};

/**
 * Quando o conteúdo do chat muda (`turn` ou `answer`), mantém a página no fim se o usuário estava lá.
 * Rolar para cima solta. Retorna a função a chamar no envio, para registrar onde o usuário está.
 */
export function useFollowBottom(key: string | null, turn: unknown, answer: unknown) {
  const stuck = useRef(false);
  const lastKey = useRef(key);

  useEffect(() => {
    let last = window.scrollY;
    const onScroll = () => {
      if (gap() < 2) stuck.current = true;
      else if (window.scrollY < last) stuck.current = false;
      else if (gap() < 80) stuck.current = true;
      last = window.scrollY;
    };
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  // Rolagem instantânea. Trocar de conversa não é conteúdo novo, salvo quando a resposta de uma conversa nova chega junto com a URL dela.
  useLayoutEffect(() => {
    const moved = lastKey.current !== key;
    lastKey.current = key;
    if ((moved ? answer : turn || answer) && stuck.current) document.documentElement.scrollTop = document.documentElement.scrollHeight;
  }, [key, turn, answer]);

  return () => {
    stuck.current = gap() < 80;
  };
}
