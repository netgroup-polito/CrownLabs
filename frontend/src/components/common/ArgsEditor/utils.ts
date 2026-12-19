/** The bounds of the args of a CrownJob and of the job section of a Template, in their CRDs. */
export const ARGS_MAX_ITEMS = 64;
export const ARG_MAX_LENGTH = 8192;

/** A path in an antd Form, as Form.Item and Form.List take it. */
export type FormPath = string | number | (string | number)[];

/**
 * The arguments that the editor stands for: absent (undefined) with the box
 * off, else the list as it is, possibly empty.
 */
export const editorArgs = (
  override: boolean | undefined,
  list: string[] | undefined,
): string[] | undefined => (override ? [...(list ?? [])] : undefined);
