// Payments helpers (lab file)
export function addFee(amount: number): number {
  return Math.round(amount * 1.015 * 100) / 100;
}

export function isStuck(status: string): boolean {
  return status === 'STUCK';
}

export function summarize(rows: { status: string }[]): number {
  return rows.filter((r) => isStuck(r.status)).length;
}

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file

// padding line for the lab file
