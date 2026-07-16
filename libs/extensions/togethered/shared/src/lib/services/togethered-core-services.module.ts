import { NgModule } from '@angular/core';
import {
  ITogetheredAppStateService,
  TogetheredAppStateService,
} from './togethered-app-state.service';

// Provides the template UI-state service. The concrete ListService is no longer
// provided here — it is bound to the TOGETHERED_SERVICE contract token by
// provideTogetheredInternal() at app bootstrap (the app is the composition root).
@NgModule({
  providers: [
    {
      provide: ITogetheredAppStateService,
      useClass: TogetheredAppStateService,
    },
  ],
})
export class TogetheredCoreServicesModule {}
