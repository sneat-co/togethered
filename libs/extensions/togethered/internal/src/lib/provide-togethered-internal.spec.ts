import { TOGETHERED_SERVICE } from '@sneat/extension-togethered-contract';
import { ListService } from './services';
import { provideTogetheredInternal } from './provide-togethered-internal';

describe('provideTogetheredInternal', () => {
  it('provides ListService and binds it to TOGETHERED_SERVICE', () => {
    const providers = provideTogetheredInternal();
    expect(providers).toContain(ListService);
    expect(providers).toContainEqual({
      provide: TOGETHERED_SERVICE,
      useExisting: ListService,
    });
  });
});
