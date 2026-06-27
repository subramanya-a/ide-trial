import type { Component } from "vue";

export interface ActivityRegionContribution {
  id: string;
  title: string;
  component: Component;
}

export interface ActivityExtensionContribution {
  id: string;
  title: string;
  order: number;
  icon: string;
  leftSidebar: ActivityRegionContribution;
  center: ActivityRegionContribution;
  rightSidebar?: ActivityRegionContribution;
}

export interface WorkbenchExtensionContribution {
  id: string;
  displayName: string;
  activity?: ActivityExtensionContribution;
}
