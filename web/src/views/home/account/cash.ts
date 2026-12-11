export interface MemberCashForm {
  password: string;
  payeeCode: string;
  account: string;
  name: string;
}

export function normalizeMemberCash(cash?: Partial<MemberCashForm> | null): MemberCashForm {
  return {
    password: '',
    payeeCode: cash?.payeeCode ?? '',
    account: cash?.account ?? '',
    name: cash?.name ?? '',
  };
}
