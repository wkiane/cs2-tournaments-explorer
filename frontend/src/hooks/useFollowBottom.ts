import { useEffect, useLayoutEffect, useRef } from 'react';

const gap = () => {
  const el = document.documentElement;
  return el.scrollHeight - el.scrollTop - window.innerHeight;
};

/**
 * Enquanto `active`, mantém a página no fim se o usuário estava lá. Rolar para cima solta.
 * Retorna a função a chamar no envio, para registrar onde o usuário está.
 */
export function useFollowBottom(active: boolean) {
  const stuck = useRef(false);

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

  // Sem dependências de propósito: qualquer render pode ter aumentado a página. Rolagem instantânea.
  useLayoutEffect(() => {
    if (active && stuck.current) document.documentElement.scrollTop = document.documentElement.scrollHeight;
  });

  return () => {
    stuck.current = gap() < 80;
  };
}
