import type { AddWordDraft } from "../types";

export function parsePipeFormat(input: string): Partial<AddWordDraft> {
  const [word, translation, explanation, example, note, level, topic] = input.split("|").map((part) => part.trim());

  return {
    ...(word ? { word } : {}),
    ...(translation ? { translation } : {}),
    ...(explanation ? { explanation } : {}),
    ...(example ? { example } : {}),
    ...(note ? { note } : {}),
    ...(level ? { level } : {}),
    ...(topic ? { topic } : {}),
  };
}
